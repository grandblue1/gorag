package implementations

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/esutil"
	"github.com/elastic/go-elasticsearch/v9/typedapi/core/search"
	"github.com/elastic/go-elasticsearch/v9/typedapi/types"
	"github.com/grandblue1/gorag/pkg/models"
)

type ElasticSearchIndexer struct {
	client      *elasticsearch.TypedClient
	bulkIndexer esutil.BulkIndexer
	index       string
}

func NewElasticSearchIndexer(address, username, password, indexName string) (*ElasticSearchIndexer, error) {
	cfg := elasticsearch.Config{
		Addresses: []string{
			address,
		},
		Username: username,
		Password: password,
		Transport: &http.Transport{
			MaxIdleConnsPerHost:   10,
			ResponseHeaderTimeout: time.Second,
			DialContext:           (&net.Dialer{Timeout: time.Second}).DialContext,
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
			},
		},
	}

	esClient, err := elasticsearch.NewTypedClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("[ElasticSearch] Error creating elasticsearch client: %v", err)
	}

	bi, err := esutil.NewBulkIndexer(esutil.BulkIndexerConfig{
		Index:         indexName,            // The default index name
		Client:        esClient,             // The Elasticsearch client
		NumWorkers:    runtime.NumCPU() / 2, // The number of worker goroutines
		FlushBytes:    int(5e+6),            // The flush threshold in bytes
		FlushInterval: 30 * time.Second,     // The periodic flush interval
	})
	if err != nil {
		return nil, fmt.Errorf("[ElasticSearch] Error creating bulk indexer: %v", err)
	}

	// Ensure the index exists
	esDB := &ElasticSearchIndexer{client: esClient, bulkIndexer: bi, index: indexName}
	if err := esDB.ensureIndex(); err != nil {
		return nil, err
	}

	return esDB, nil
}

func (es *ElasticSearchIndexer) ensureIndex() error {
	exists, err := es.client.Indices.Exists(es.index).Do(context.Background())
	if err != nil {
		return fmt.Errorf("[ElasticSearch] failed to check if index exists: %w", err)
	}
	if exists {
		return nil
	}

	_, err = es.client.Indices.Create(es.index).Do(context.Background())
	if err != nil {
		return fmt.Errorf("[ElasticSearch] failed to create index: %w", err)
	}

	return nil
}

func (es *ElasticSearchIndexer) IndexDocument(ctx context.Context, docs []models.Document) error {
	for _, doc := range docs {
		_, err := es.client.Index(es.index).Id(doc.ID).Request(doc).Do(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
func (es *ElasticSearchIndexer) IndexDocumentsBatched(ctx context.Context, docs []models.Document) error {
	var countSuccessful uint64
	for _, doc := range docs {
		data, err := json.Marshal(doc)
		if err != nil {
			return fmt.Errorf("[ElasticSearch] failed to marshal document: %w", err)
		}
		err = es.bulkIndexer.Add(ctx, esutil.BulkIndexerItem{
			Action:     "index",
			DocumentID: doc.ID,
			Body:       bytes.NewReader(data),
			OnSuccess: func(ctx context.Context, item esutil.BulkIndexerItem, res esutil.BulkIndexerResponseItem) {
				atomic.AddUint64(&countSuccessful, 1)
			},
			OnFailure: func(ctx context.Context, item esutil.BulkIndexerItem, res esutil.BulkIndexerResponseItem, err error) {
				if err != nil {
					log.Printf("[ElasticSearch] ERROR: %s", err)
				} else {
					log.Printf("[ElasticSearch] ERROR: %s: %s", res.Error.Type, res.Error.Reason)
				}
			},
		})
		if err != nil {
			return fmt.Errorf("[ElasticSearch] failed to add document to bulk indexer: %w", err)
		}
	}

	return nil
}

func (es *ElasticSearchIndexer) Search(ctx context.Context, query string, topK int) ([]models.SearchResult, error) {
	var results []models.SearchResult

	response, err := es.client.Search().Index(es.index).Request(
		&search.Request{
			Size: &topK,
			Query: &types.Query{
				Match: map[string]types.MatchQuery{
					"content": {
						Query: query,
					},
				},
			},
		},
	).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("[ElasticSearch] search request failed: %w", err)
	}

	for _, hit := range response.Hits.Hits {
		var doc models.Document
		if hit.Source_ != nil {
			if err := json.Unmarshal(hit.Source_, &doc); err != nil {
				return nil, fmt.Errorf("[ElasticSearch] failed to unmarshal hit source: %w", err)
			}
		}

		var score float64
		if hit.Score_ != nil {
			score = float64(*hit.Score_)
		}

		results = append(results, models.SearchResult{
			Document: doc,
			Score:    score,
		})
	}

	return results, nil
}

func (es *ElasticSearchIndexer) Close(ctx context.Context) error {
	err := es.client.Close(ctx)
	if err != nil {
		return fmt.Errorf("[ElasticSearch] failed to close client: %w", err)
	}

	err = es.bulkIndexer.Close(ctx)
	if err != nil {
		return fmt.Errorf("[ElasticSearch] failed to close bulk indexer: %w", err)
	}

	return nil
}
