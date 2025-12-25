package loader

import (
	"context"

	"github.com/grandblue1/gorag/internal/db"
	"github.com/grandblue1/gorag/pkg/models"
)

type ElasticLoader struct {
	client db.ElasticSearchDB
}

// NewElasticLoader creates a new ElasticLoader with the given ElasticSearchDB client.
func NewElasticLoader(client db.ElasticSearchDB) *ElasticLoader {
	return &ElasticLoader{
		client: client,
	}
}

// UpsertDocuments upserts the given documents into the ElasticSearchDB.
func (el *ElasticLoader) UpsertDocuments(ctx context.Context, docs []models.Document) error {
	return el.client.IndexingDocumentsBatched(ctx, docs)
}

// Close closes the underlying ElasticSearchDB connection.
func (el *ElasticLoader) Close(ctx context.Context) error {
	return el.client.Close(ctx)
}
