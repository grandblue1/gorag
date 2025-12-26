package base

import (
	"context"

	"github.com/grandblue1/gorag/pkg/models"
)

type ParserService interface {
	ParsePDF(ctx context.Context, filePath string) (*models.ParsedDocument, error)
}

type PythonOutput struct {
	DocumentID string                 `json:"document_id"`
	Pages      []PythonPage           `json:"pages"`
	Metadata   map[string]interface{} `json:"metadata"`
}

type PythonPage struct {
	PageNumber int           `json:"page_number"`
	Text       string        `json:"text"`
	Images     []PythonImage `json:"images"`
	Tables     []PythonTable `json:"tables"`
}

type PythonImage struct {
	ImageID    string `json:"image_id"`
	PageNumber int    `json:"page_number"`
	DataBase64 string `json:"data_base64"`
	Format     string `json:"format"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
}

type PythonTable struct {
	TableID    string     `json:"table_id"`
	PageNumber int        `json:"page_number"`
	Data       [][]string `json:"data"`
	Headers    []string   `json:"headers"`
	BBox       struct {
		X0 float64 `json:"x0"`
		Y0 float64 `json:"y0"`
		X1 float64 `json:"x1"`
		Y1 float64 `json:"y1"`
	} `json:"bbox"`
}
