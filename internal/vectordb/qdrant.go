package vectordb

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
	client         pb.PointsClient
	collectionName string
}

func NewQDrantClient(address, collectionName string) (*QDrantClient, error) {
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to QDrant: %v", err)
	}
	return &QDrantClient{
		client:         pb.NewPointsClient(conn),
		collectionName: collectionName,
	}, nil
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
		payload["content"] = &pb.Value{Kind: &pb.Value_StringValue{StringValue: doc.Content}}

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

func (q *QDrantClient) Search(ctx context.Context, queryVector []float32, topK int) ([]models.SearchResult, error) {
	// Create SearchPoints request
	resp, err := q.client.Search(ctx, &pb.SearchPoints{
		CollectionName: q.collectionName,
		Vector:         queryVector,
		Limit:          uint64(topK),
		WithPayload:    &pb.WithPayloadSelector{SelectorOptions: &pb.WithPayloadSelector_Enable{Enable: true}},
	})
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
