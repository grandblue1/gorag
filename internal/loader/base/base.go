package base

import (
	"context"

	"github.com/grandblue1/gorag/pkg/models"
)

type LoaderService interface {
	IndexDocuments(ctx context.Context, docs []models.Document) error
	Close(ctx context.Context) error
}
