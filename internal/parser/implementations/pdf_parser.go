package implementations

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/bytedance/sonic"
	"github.com/grandblue1/gorag/internal/parser/base"
	"github.com/grandblue1/gorag/pkg/models"
)

// PDFParser calls the Python PDF extraction service via HTTP
type PDFParser struct {
	serviceURL string
	client     *http.Client
}

// NewPDFParser creates a new HTTP-based PDF parser
func NewPDFParser(serviceURL string) *PDFParser {
	return &PDFParser{
		serviceURL: serviceURL,
		client: &http.Client{
			Timeout: 5 * time.Minute, // Long timeout for large PDFs
		},
	}
}

func (p *PDFParser) ParsePDF(ctx context.Context, filePath string) (*models.ParsedDocument, error) {
	// Open PDF file
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer file.Close()

	// Create multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("failed to copy file: %w", err)
	}

	writer.Close()

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", p.serviceURL+"/extract", body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Send request
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("service returned error %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// Read response
	responseBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse JSON response using the same logic as subprocess version
	var pythonOutput base.PythonOutput

	if err := sonic.Unmarshal(responseBytes, &pythonOutput); err != nil {
		return nil, fmt.Errorf("failed to parse python output: %w", err)
	}

	// Convert to ParsedDocument using shared extraction functions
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
			BBox: models.BoundingBox{
				X0: tbl.BBox.X0,
				Y0: tbl.BBox.Y0,
				X1: tbl.BBox.X1,
				Y1: tbl.BBox.Y1,
			},
		}
	}

	return result
}
