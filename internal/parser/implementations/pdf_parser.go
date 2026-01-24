package implementations

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/bytedance/sonic"
	"github.com/grandblue1/gorag/internal/parser/base"
	"github.com/grandblue1/gorag/pkg/models"
)

// PDFParser parses raw JSON content from Python service into ParsedDocument
type PDFParser struct{}

// NewPDFParser creates a new PDF parser
func NewPDFParser() *PDFParser {
	return &PDFParser{}
}

// ParsePDF is kept for interface compatibility but not used in webhook flow
func (p *PDFParser) ParsePDF(ctx context.Context, filePath string) (*models.ParsedDocument, error) {
	return nil, fmt.Errorf("ParsePDF not implemented for webhook-based parser, use ParseFromJSON instead")
}

// ParseFromJSON parses raw JSON bytes (from webhook) into ParsedDocument
func (p *PDFParser) ParseFromJSON(ctx context.Context, jsonData []byte) (*models.ParsedDocument, error) {
	// Parse JSON into PythonOutput format
	var pythonOutput base.PythonOutput

	if err := sonic.Unmarshal(jsonData, &pythonOutput); err != nil {
		return nil, fmt.Errorf("failed to parse python output: %w", err)
	}

	// Convert to ParsedDocument
	pages := make([]models.PageContent, 0, len(pythonOutput.Pages))
	for _, page := range pythonOutput.Pages {
		images, err := extractImages(page.Images)
		if err != nil {
			return nil, fmt.Errorf("failed to extract images for page %d: %w", page.PageNumber, err)
		}

		tables := extractTables(page.Tables)

		pages = append(pages, models.PageContent{
			PageNumber: page.PageNumber,
			Text:       page.Text,
			Images:     images,
			Tables:     tables,
		})
	}

	return &models.ParsedDocument{
		DocumentID: pythonOutput.DocumentID,
		Pages:      pages,
		Metadata:   pythonOutput.Metadata,
	}, nil
}

func extractImages(images []base.PythonImage) ([]models.ExtractedImage, error) {
	result := make([]models.ExtractedImage, len(images))
	for j, img := range images {
		// Properly decode base64 image data
		imageData, err := base64.StdEncoding.DecodeString(img.DataBase64)
		if err != nil {
			return nil, fmt.Errorf("failed to decode base64 for image %s: %w", img.ImageID, err)
		}

		result[j] = models.ExtractedImage{
			ImageID:    img.ImageID,
			PageNumber: img.PageNumber,
			Data:       imageData,
			Format:     img.Format,
			Width:      img.Width,
			Height:     img.Height,
		}
	}

	return result, nil
}

func extractTables(tables []base.PythonTable) []models.ExtractedTable {
	result := make([]models.ExtractedTable, len(tables))
	for i, tbl := range tables {
		result[i] = models.ExtractedTable{
			TableID:    tbl.TableID,
			PageNumber: tbl.PageNumber,
			Data:       tbl.Data,
			Headers:    tbl.Headers,
		}
	}

	return result
}
