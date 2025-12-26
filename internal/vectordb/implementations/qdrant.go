package implementations

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/grandblue1/gorag/pkg/models"
	pb "github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type QDrantClient struct {
	conn              *grpc.ClientConn
	client            pb.PointsClient
	collectionsClient pb.CollectionsClient
	collectionName    string
	vectorSize        uint64
}

func NewQDrantClient(address, collectionName string) (*QDrantClient, error) {
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to QDrant: %v", err)
	}

	client := &QDrantClient{
		conn:              conn,
		client:            pb.NewPointsClient(conn),
		collectionsClient: pb.NewCollectionsClient(conn),
		collectionName:    collectionName,
		vectorSize:        384, // Default embedding size, will be set dynamically
	}

	// Ensure collection exists
	if err := client.ensureCollectionExists(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ensure collection exists: %v", err)
	}

	return client, nil
}

func (q *QDrantClient) ensureCollectionExists(ctx context.Context) error {
	// Check if collection exists
	exists, err := q.collectionsClient.CollectionExists(ctx, &pb.CollectionExistsRequest{
		CollectionName: q.collectionName,
	})
	if err != nil {
		return fmt.Errorf("failed to check collection existence: %v", err)
	}

	if exists.GetResult().GetExists() {
		return nil // Collection already exists
	}

	// Create collection with vector configuration
	_, err = q.collectionsClient.Create(ctx, &pb.CreateCollection{
		CollectionName: q.collectionName,
		VectorsConfig: &pb.VectorsConfig{
			Config: &pb.VectorsConfig_Params{
				Params: &pb.VectorParams{
					Size:     q.vectorSize,
					Distance: pb.Distance_Cosine,
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create collection: %v", err)
	}

	return nil
}

func (q *QDrantClient) UpsertDocuments(ctx context.Context, docs []models.Document) error {
	points := make([]*pb.PointStruct, 0, len(docs))
	for _, doc := range docs {

		// Initialize ID if not present
		if doc.ID == "" {
			doc.ID = uuid.New().String()
		}

		// Create the Payload for the point
		payload := make(map[string]*pb.Value)
		payload["id"] = &pb.Value{Kind: &pb.Value_StringValue{StringValue: doc.ID}}
		payload["content"] = &pb.Value{Kind: &pb.Value_StringValue{StringValue: doc.Content}}
		payload["type"] = &pb.Value{Kind: &pb.Value_StringValue{StringValue: string(doc.Type)}}
		payload["image_url"] = &pb.Value{Kind: &pb.Value_StringValue{StringValue: doc.ImageURL}}
		if doc.ParentID != "" {
			payload["parent_id"] = &pb.Value{Kind: &pb.Value_StringValue{StringValue: doc.ParentID}}
		}

		// Add metadata fields
		for k, v := range doc.Metadata {
			if strVal, ok := v.(string); ok {
				payload[k] = &pb.Value{Kind: &pb.Value_StringValue{StringValue: strVal}}
			}
		}

		// Create Vectors Value
		vectors := &pb.Vectors{VectorsOptions: &pb.Vectors_Vector{Vector: &pb.Vector{Data: doc.Embedding}}}

		// Create Id PointID Value
		pointID := &pb.PointId{PointIdOptions: &pb.PointId_Uuid{Uuid: doc.ID}}

		// Create PointStruct
		point := &pb.PointStruct{
			Id:      pointID,
			Payload: payload,
			Vectors: vectors,
		}

		// Append to points slice
		points = append(points, point)
	}

	// Create UpsertPoints request
	req := &pb.UpsertPoints{
		CollectionName: q.collectionName,
		Points:         points,
	}

	// Execute Upsert
	if _, err := q.client.Upsert(ctx, req); err != nil {
		return fmt.Errorf("failed to upsert points: %v", err)
	}

	return nil
}

func (q *QDrantClient) Search(ctx context.Context, queryVector []float32, topK int, scoreThreshold float32) ([]models.SearchResult, error) {
	// Create SearchPoints request with score threshold
	searchRequest := &pb.SearchPoints{
		CollectionName: q.collectionName,
		Vector:         queryVector,
		Limit:          uint64(topK),
		WithPayload:    &pb.WithPayloadSelector{SelectorOptions: &pb.WithPayloadSelector_Enable{Enable: true}},
	}

	// Add score threshold if specified (> 0)
	if scoreThreshold > 0 {
		searchRequest.ScoreThreshold = &scoreThreshold
	}

	resp, err := q.client.Search(ctx, searchRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to search points: %v", err)
	}

	// Process response
	results := make([]models.SearchResult, 0, len(resp.Result))
	for _, point := range resp.GetResult() {
		content := ""
		metadata := make(map[string]interface{})

		if payload := point.Payload; payload != nil {
			if contentVal, ok := payload["content"]; ok {
				if strVal := contentVal.GetStringValue(); strVal != "" {
					content = strVal
				}
			}

			for k, v := range payload {
				if k != "content" {
					if strVal := v.GetStringValue(); strVal != "" {
						metadata[k] = strVal
					}
				}
			}
		}

		results = append(results, models.SearchResult{
			Document: models.Document{
				ID:       point.GetId().GetUuid(),
				Content:  content,
				Metadata: metadata,
			},
			Score: float64(point.GetScore()),
		})
	}

	return results, nil
}
func (q *QDrantClient) SearchByGroups(
	ctx context.Context,
	queryVector []float32,
	topGroups, // Top N pages
	resultsPerGroup int, // Top K results per page
	scoreThreshold float32,
) ([]models.GroupedResults, error) {
	// Create SearchPoints request with score threshold
	searchRequest := &pb.SearchPointGroups{
		CollectionName: q.collectionName,
		Vector:         queryVector,
		Limit:          uint32(topGroups),
		WithPayload: &pb.WithPayloadSelector{
			SelectorOptions: &pb.WithPayloadSelector_Enable{Enable: true},
		},
		GroupBy:   "parent_id",
		GroupSize: uint32(resultsPerGroup),
	}
	// Add score threshold if specified
	if scoreThreshold > 0 {
		searchRequest.ScoreThreshold = &scoreThreshold
	}

	resp, err := q.client.SearchGroups(ctx, searchRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to search groups: %w", err)
	}

	// Process response
	var groupedResults []models.GroupedResults
	for _, group := range resp.GetResult().Groups {
		var results []models.SearchResult
		for _, hit := range group.GetHits() {
			doc := convertPayloadToDocument(hit.GetPayload())
			results = append(results, models.SearchResult{
				Document: doc,
				Score:    float64(hit.GetScore()),
			})
		}
		groupedResults = append(groupedResults, models.GroupedResults{
			ParentID: group.GetId().GetStringValue(),
			Results:  results,
		})
	}

	return groupedResults, nil
}

func convertPayloadToDocument(payload map[string]*pb.Value) models.Document {
	var doc models.Document
	for key, value := range payload {
		switch key {
		case "id":
			doc.ID = value.GetStringValue()
		case "content":
			doc.Content = value.GetStringValue()
		case "parent_id":
			doc.ParentID = value.GetStringValue()
		case "type":
			doc.Type = models.DocumentType(value.GetStringValue())
		case "image_url":
			doc.ImageURL = value.GetStringValue()
		default:
			if strVal := value.GetStringValue(); strVal != "" {
				if doc.Metadata == nil {
					doc.Metadata = make(map[string]interface{})
				}
				if strVal != "content" {
					doc.Metadata[key] = strVal
				}
			}
		}
	}

	return doc
}
func (q *QDrantClient) Close() error {
	if q.conn != nil {
		return q.conn.Close()
	}
	return nil
}
