package processor

import (
	"context"
	"fmt"
	"log"

	chunker "github.com/grandblue1/gorag/internal/chunker/implementations"
	embeddingBase "github.com/grandblue1/gorag/internal/embedding/base"
	loaderBase "github.com/grandblue1/gorag/internal/loader/base"
	"github.com/grandblue1/gorag/internal/worker/base"
	"github.com/grandblue1/gorag/pkg/models"
)

// DocumentProcessor handles the shared document processing pipeline:
// text chunking + embedding, table processing, image processing, and indexing.
type DocumentProcessor struct {
	embService embeddingBase.EmbeddingService
	loader     loaderBase.LoaderService
	chunker    *chunker.TextSplitter
}

// NewDocumentProcessor creates a new DocumentProcessor.
func NewDocumentProcessor(
	embService embeddingBase.EmbeddingService,
	loader loaderBase.LoaderService,
	chunker *chunker.TextSplitter,
) *DocumentProcessor {
	return &DocumentProcessor{
		embService: embService,
		loader:     loader,
		chunker:    chunker,
	}
}

// ProcessDocument runs the full processing pipeline for a parsed document:
// text chunks, tables, images → generate embeddings → index all documents.
func (dp *DocumentProcessor) ProcessDocument(ctx context.Context, jobID string, parsedDoc *models.ParsedDocument) error {
	var allDocs []models.Document

	// Step 1: Process text chunks
	textDocs, err := dp.processTextChunks(ctx, parsedDoc)
	if err != nil {
		return fmt.Errorf("failed to process text: %w", err)
	}
	allDocs = append(allDocs, textDocs...)

	// Step 2: Process tables
	tableDocs, err := dp.processTables(ctx, parsedDoc)
	if err != nil {
		return fmt.Errorf("failed to process tables: %w", err)
	}
	allDocs = append(allDocs, tableDocs...)

	// Step 3: Process images (placeholder)
	imageDocs, err := dp.processImages(parsedDoc)
	if err != nil {
		return fmt.Errorf("failed to process images: %w", err)
	}
	allDocs = append(allDocs, imageDocs...)

	// Step 4: Index all documents
	if len(allDocs) > 0 {
		if err := dp.loader.IndexDocuments(ctx, allDocs); err != nil {
			return fmt.Errorf("failed to index documents: %w", err)
		}
	} else {
		log.Printf("Job %s: no documents to index", jobID)
	}

	log.Printf("Job %s completed: %d text chunks, %d tables, %d images",
		jobID, len(textDocs), len(tableDocs), len(imageDocs))

	return nil
}

// processTextChunks extracts text from pages, chunks it, and creates text documents.
func (dp *DocumentProcessor) processTextChunks(ctx context.Context, parsedDoc *models.ParsedDocument) ([]models.Document, error) {
	var fullText string
	for _, page := range parsedDoc.Pages {
		fullText += page.Text + "\n\n"
	}

	chunks := dp.chunker.SplitText(fullText)
	if len(chunks) == 0 {
		return []models.Document{}, nil
	}

	embeddings, err := dp.embService.BatchGenerateEmbeddings(ctx, chunks)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embeddings: %w", err)
	}

	textDocs := make([]models.Document, len(chunks))
	for i, chunk := range chunks {
		textDocs[i] = models.Document{
			ID:        fmt.Sprintf("%s_text_chunk_%d", parsedDoc.DocumentID, i),
			ParentID:  parsedDoc.DocumentID,
			Type:      models.DocumentTypeText,
			Content:   chunk,
			Metadata:  parsedDoc.Metadata,
			Embedding: embeddings[i],
		}
	}

	return textDocs, nil
}

// processTables converts tables to markdown and generates embeddings.
func (dp *DocumentProcessor) processTables(ctx context.Context, parsedDoc *models.ParsedDocument) ([]models.Document, error) {
	var tableDocs []models.Document

	for _, page := range parsedDoc.Pages {
		for i, table := range page.Tables {
			content := base.ConvertTableToMarkdown(table)
			if content == "" {
				continue
			}

			embedding, err := dp.embService.GenerateEmbedding(ctx, content)
			if err != nil {
				log.Printf("Failed to embed table %s: %v (skipping)", table.TableID, err)
				continue
			}

			tableDoc := models.Document{
				ID:        fmt.Sprintf("%s_page_%d_table_%d", parsedDoc.DocumentID, page.PageNumber, i),
				ParentID:  parsedDoc.DocumentID,
				Type:      models.DocumentTypeTable,
				Content:   content,
				Embedding: embedding,
				Metadata: map[string]interface{}{
					"page_number":  page.PageNumber,
					"table_id":     table.TableID,
					"row_count":    len(table.Data),
					"column_count": len(table.Headers),
					"has_headers":  len(table.Headers) > 0,
					"source_type":  "pdf",
				},
			}

			// Merge parent metadata
			for k, v := range parsedDoc.Metadata {
				if _, exists := tableDoc.Metadata[k]; !exists {
					tableDoc.Metadata[k] = v
				}
			}

			tableDocs = append(tableDocs, tableDoc)
		}
	}

	return tableDocs, nil
}

// processImages is a placeholder for future vision processing.
func (dp *DocumentProcessor) processImages(parsedDoc *models.ParsedDocument) ([]models.Document, error) {
	imageCount := 0
	for _, page := range parsedDoc.Pages {
		imageCount += len(page.Images)
	}

	if imageCount > 0 {
		log.Printf("Found %d images (vision processing not yet implemented)", imageCount)
	}

	return nil, nil
}
