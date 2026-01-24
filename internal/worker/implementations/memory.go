package implementations

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	chunker "github.com/grandblue1/gorag/internal/chunker/implementations"
	embeddingBase "github.com/grandblue1/gorag/internal/embedding/base"
	loaderBase "github.com/grandblue1/gorag/internal/loader/base"
	"github.com/grandblue1/gorag/internal/worker/base"
	"github.com/grandblue1/gorag/pkg/models"
)

// ProcessTask represents a job to be processed by workers
type ProcessTask struct {
	JobID  string
	Result *models.ParsedDocument
}

// InMemoryWorker implements Worker interface with in-memory job storage
type InMemoryWorker struct {
	jobs        map[string]*base.Job
	jobsMux     sync.RWMutex
	taskQueue   chan ProcessTask // Tasks to process (from webhooks)
	workerCount int
	stopChan    chan struct{}
	wg          sync.WaitGroup
	embService  embeddingBase.EmbeddingService
	loader      loaderBase.LoaderService
	chunker     *chunker.TextSplitter
}

// NewInMemoryWorker creates a new in-memory worker
func NewInMemoryWorker(
	workerCount int,
	embService embeddingBase.EmbeddingService,
	loader loaderBase.LoaderService,
	chunker *chunker.TextSplitter,
) *InMemoryWorker {
	return &InMemoryWorker{
		jobs:        make(map[string]*base.Job),
		taskQueue:   make(chan ProcessTask, 100),
		workerCount: workerCount,
		stopChan:    make(chan struct{}),
		embService:  embService,
		loader:      loader,
		chunker:     chunker,
	}
}

// Start begins the worker processing loop
func (w *InMemoryWorker) Start() {
	log.Printf("Starting %d workers", w.workerCount)

	for workerId := 0; workerId < w.workerCount; workerId++ {
		w.wg.Add(1)
		go w.worker(workerId)
	}
}

// Stop gracefully shuts down the worker
func (w *InMemoryWorker) Stop() {
	log.Println("Stopping workers...")

	// Signal all workers to stop
	close(w.stopChan)

	// Wait for all workers to finish processing current tasks
	w.wg.Wait()

	// Now safe to close the task queue
	close(w.taskQueue)

	log.Println("All workers stopped gracefully")
}

// SubmitJob creates a new job in pending state
func (w *InMemoryWorker) SubmitJob(jobID string) error {
	w.jobsMux.Lock()
	defer w.jobsMux.Unlock()

	if _, exists := w.jobs[jobID]; exists {
		return fmt.Errorf("job %s already exists", jobID)
	}

	job := &base.Job{
		ID:        jobID,
		Status:    base.JobStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	w.jobs[jobID] = job
	log.Printf("Job %s submitted", jobID)

	return nil
}

// GetJob retrieves job status and result
func (w *InMemoryWorker) GetJob(jobID string) (*base.Job, bool) {
	w.jobsMux.RLock()
	defer w.jobsMux.RUnlock()

	job, exists := w.jobs[jobID]
	return job, exists
}

// ProcessWebhook handles incoming webhook with parsed document
func (w *InMemoryWorker) ProcessWebhook(jobID string, status base.JobStatus, result *models.ParsedDocument, errorMsg string) error {
	w.jobsMux.Lock()
	job, exists := w.jobs[jobID]
	if !exists {
		w.jobsMux.Unlock()
		return fmt.Errorf("job %s not found", jobID)
	}

	// Update job status from webhook
	job.Status = base.JobStatusProcessing
	job.UpdatedAt = time.Now()
	w.jobsMux.Unlock()

	// Handle webhook result
	if status == base.JobStatusFailed {
		// Python service reported failure
		w.jobsMux.Lock()
		job.Status = base.JobStatusFailed
		job.Error = errorMsg
		job.UpdatedAt = time.Now()
		w.jobsMux.Unlock()

		log.Printf("Job %s failed: %s", jobID, errorMsg)
		return nil
	}

	// Queue task for async processing (chunking, embedding, etc.)
	select {
	case w.taskQueue <- ProcessTask{JobID: jobID, Result: result}:
		log.Printf("Job %s queued for processing", jobID)
		return nil
	default:
		w.jobsMux.Lock()
		job.Status = base.JobStatusFailed
		job.Error = "task queue is full"
		job.UpdatedAt = time.Now()
		w.jobsMux.Unlock()

		return fmt.Errorf("task queue is full")
	}
}

// worker processes tasks from the queue
func (w *InMemoryWorker) worker(workerID int) {
	defer w.wg.Done()

	log.Printf("Worker %d started", workerID)

	for {
		select {
		case <-w.stopChan:
			log.Printf("Worker %d stopped", workerID)
			return

		case task, ok := <-w.taskQueue:
			if !ok {
				log.Printf("Worker %d: task queue closed", workerID)
				return
			}

			w.processTask(workerID, task)
		}
	}
}

// processTables processes tables as separate documents with type Table
func (w *InMemoryWorker) processTables(ctx context.Context, workerID int, parsedDoc *models.ParsedDocument) ([]models.Document, error) {
	var tableDocs []models.Document
	tableCount := 0

	for _, page := range parsedDoc.Pages {
		for i, table := range page.Tables {
			// Convert table to Markdown format
			content := convertTableToMarkdown(table)
			if content == "" {
				log.Printf("Worker %d: skipping empty table on page %d", workerID, page.PageNumber)
				continue
			}

			// Generate embedding for table content
			embedding, err := w.embService.GenerateEmbedding(ctx, content)
			if err != nil {
				log.Printf("Worker %d: failed to embed table %s: %v (skipping)", workerID, table.TableID, err)
				continue // Skip this table, don't fail entire job
			}

			// Create table document with rich metadata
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

			// Merge with parent metadata
			for k, v := range parsedDoc.Metadata {
				if _, exists := tableDoc.Metadata[k]; !exists {
					tableDoc.Metadata[k] = v
				}
			}

			tableDocs = append(tableDocs, tableDoc)
			tableCount++
		}
	}

	log.Printf("Worker %d: processed %d tables", workerID, tableCount)
	return tableDocs, nil
}

// processImages creates placeholder image documents for future vision processing
func (w *InMemoryWorker) processImages(ctx context.Context, workerID int, parsedDoc *models.ParsedDocument) ([]models.Document, error) {
	var imageDocs []models.Document

	// TODO: Implement image processing pipeline
	// Step 1: Save images to storage (local/S3)
	// Step 2: Generate captions using vision model (BLIP-2, GPT-4V, LLaVA)
	// Step 3: Extract text using OCR if needed (PaddleOCR)
	// Step 4: Generate embeddings from captions
	// Step 5: Store image path in ImageURL field

	imageCount := countImages(parsedDoc)
	if imageCount > 0 {
		log.Printf("Worker %d: found %d images (vision processing not yet implemented)", workerID, imageCount)
	}

	// For now, return empty slice - images will be added in future PR
	return imageDocs, nil
}

// processTask handles the actual document processing (chunking, embedding, storage)
// Processes text, tables, and images as separate document types
func (w *InMemoryWorker) processTask(workerID int, task ProcessTask) {
	log.Printf("Worker %d processing job %s", workerID, task.JobID)

	w.jobsMux.RLock()
	job, exists := w.jobs[task.JobID]
	w.jobsMux.RUnlock()

	if !exists {
		log.Printf("Worker %d: job %s not found", workerID, task.JobID)
		return
	}

	ctx := context.Background()
	var allDocs []models.Document

	// Step 1: Process text chunks
	textDocs, err := w.processTextChunks(ctx, workerID, task.Result)
	if err != nil {
		w.markJobFailed(job, fmt.Sprintf("failed to process text: %v", err))
		log.Printf("Worker %d: failed to process text for job %s: %v", workerID, task.JobID, err)
		return
	}
	allDocs = append(allDocs, textDocs...)

	// Step 2: Process tables as separate documents
	tableDocs, err := w.processTables(ctx, workerID, task.Result)
	if err != nil {
		w.markJobFailed(job, fmt.Sprintf("failed to process tables: %v", err))
		log.Printf("Worker %d: failed to process tables for job %s: %v", workerID, task.JobID, err)
		return
	}
	allDocs = append(allDocs, tableDocs...)

	// Step 3: Process images (placeholder for future implementation)
	imageDocs, err := w.processImages(ctx, workerID, task.Result)
	if err != nil {
		w.markJobFailed(job, fmt.Sprintf("failed to process images: %v", err))
		log.Printf("Worker %d: failed to process images for job %s: %v", workerID, task.JobID, err)
		return
	}
	allDocs = append(allDocs, imageDocs...)

	// Step 4: Index all documents (text + tables + images)
	if len(allDocs) > 0 {
		if err := w.loader.IndexDocuments(ctx, allDocs); err != nil {
			w.markJobFailed(job, fmt.Sprintf("failed to index documents: %v", err))
			log.Printf("Worker %d: failed to index documents for job %s: %v", workerID, task.JobID, err)
			return
		}
	} else {
		log.Printf("Worker %d: no documents to index for job %s", workerID, task.JobID)
	}

	// Mark job as completed
	w.markJobCompleted(job, task.Result)

	log.Printf("Worker %d completed job %s (%d pages, %d text chunks, %d tables, %d images)",
		workerID, task.JobID,
		len(task.Result.Pages),
		len(textDocs),
		len(tableDocs),
		len(imageDocs))
}

// processTextChunks extracts text from pages, chunks it, and creates text documents
func (w *InMemoryWorker) processTextChunks(ctx context.Context, workerID int, parsedDoc *models.ParsedDocument) ([]models.Document, error) {
	// Extract and concatenate text from all pages (excluding tables - they're processed separately)
	var fullText string
	for _, page := range parsedDoc.Pages {
		fullText += page.Text + "\n\n"
	}

	// Chunk the text
	chunks := w.chunker.SplitText(fullText)
	if len(chunks) == 0 {
		log.Printf("Worker %d: no text chunks generated", workerID)
		return []models.Document{}, nil
	}

	log.Printf("Worker %d: generated %d text chunks", workerID, len(chunks))

	// Generate embeddings for chunks
	embeddings, err := w.embService.BatchGenerateEmbeddings(ctx, chunks)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// Create text document objects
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

// markJobCompleted marks a job as completed
func (w *InMemoryWorker) markJobCompleted(job *base.Job, result *models.ParsedDocument) {
	w.jobsMux.Lock()
	job.Result = result
	job.Status = base.JobStatusCompleted
	job.UpdatedAt = time.Now()
	w.jobsMux.Unlock()
}

// markJobFailed marks a job as failed with error message
func (w *InMemoryWorker) markJobFailed(job *base.Job, errorMsg string) {
	w.jobsMux.Lock()
	job.Status = base.JobStatusFailed
	job.Error = errorMsg
	job.UpdatedAt = time.Now()
	w.jobsMux.Unlock()
}

// Helper functions
func countImages(doc *models.ParsedDocument) int {
	count := 0
	for _, page := range doc.Pages {
		count += len(page.Images)
	}
	return count
}

func countTables(doc *models.ParsedDocument) int {
	count := 0
	for _, page := range doc.Pages {
		count += len(page.Tables)
	}
	return count
}

// convertTableToMarkdown converts a table structure to markdown format
// This format is LLM-friendly and preserves table structure for better retrieval
func convertTableToMarkdown(table models.ExtractedTable) string {
	if len(table.Data) == 0 {
		return ""
	}

	var markdown string

	// Add headers if available
	if len(table.Headers) > 0 {
		// Header row
		markdown += "| " + joinWithSeparator(table.Headers, " | ") + " |\n"

		// Separator row (markdown table syntax)
		separators := make([]string, len(table.Headers))
		for i := range separators {
			separators[i] = "---"
		}
		markdown += "| " + joinWithSeparator(separators, " | ") + " |\n"
	}

	// Data rows
	for _, row := range table.Data {
		markdown += "| " + joinWithSeparator(row, " | ") + " |\n"
	}

	return markdown
}

func joinWithSeparator(items []string, separator string) string {
	result := ""
	for i, item := range items {
		if i > 0 {
			result += separator
		}
		result += item
	}
	return result
}
