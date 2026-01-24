package api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	chunker "github.com/grandblue1/gorag/internal/chunker/implementations"
	embeddingBase "github.com/grandblue1/gorag/internal/embedding/base"
	parserimpls "github.com/grandblue1/gorag/internal/parser/implementations"
	"github.com/grandblue1/gorag/internal/rag"
	vectordbBase "github.com/grandblue1/gorag/internal/vectordb/base"
	webhookbase "github.com/grandblue1/gorag/internal/webhook/base"
	workerbase "github.com/grandblue1/gorag/internal/worker/base"
	"github.com/grandblue1/gorag/pkg/models"
)

type Server struct {
	ragPipeline      *rag.RAGPipeline
	embService       embeddingBase.EmbeddingService
	vectorDB         vectordbBase.VectorDBService
	chunker          *chunker.TextSplitter
	worker           workerbase.Worker
	pdfParser        *parserimpls.PDFParser
	pythonServiceURL string
	webhookURL       string
	uploadDir        string
}

func NewServer(rp *rag.RAGPipeline, emb embeddingBase.EmbeddingService, vdb vectordbBase.VectorDBService, splitter *chunker.TextSplitter) *Server {
	return &Server{
		ragPipeline: rp,
		embService:  emb,
		vectorDB:    vdb,
		chunker:     splitter,
	}
}

// SetPDFIngestion configures PDF ingestion components
func (s *Server) SetPDFIngestion(worker workerbase.Worker, pythonServiceURL, webhookURL, uploadDir string) {
	s.worker = worker
	s.pdfParser = parserimpls.NewPDFParser()
	s.pythonServiceURL = pythonServiceURL
	s.webhookURL = webhookURL
	s.uploadDir = uploadDir

	os.MkdirAll(uploadDir, 0755)
}

type FiberServer struct {
	Port   int
	server *Server
	app    *fiber.App
}

func NewFiberServer(port int, server *Server) *FiberServer {
	return &FiberServer{
		Port:   port,
		server: server,
		app:    fiber.New(),
	}
}
func (fs *FiberServer) Use(interceptor fiber.Handler) {
	if fs.app != nil {
		fs.app.Use(interceptor)
	}
}
func (fs *FiberServer) RegisterRoutes() {
	if fs.app == nil {
		fs.app = fiber.New()
	}

	// RAG endpoints
	fs.app.Post("/ingest", fs.server.handleIngest)
	fs.app.Post("/query", fs.server.handleQuery)

	// PDF ingestion endpoints (if worker configured)
	if fs.server.worker != nil {
		fs.app.Post("/api/pdf/ingest", fs.server.handlePDFIngest)
		fs.app.Get("/api/jobs/status", fs.server.handleJobStatus)
		fs.app.Post("/webhook/pdf-processed", fs.server.handlePDFWebhook)
	}

	fs.app.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "healthy"})
	})
}

func (fs *FiberServer) Start() error {
	if fs.app == nil {
		fs.RegisterRoutes()
	}

	address := fmt.Sprintf(":%d", fs.Port)
	log.Printf("Server starting on %s", address)
	return fs.app.Listen(address)
}

// handleIngest handles document ingestion
func (s *Server) handleIngest(c *fiber.Ctx) error {
	var req struct {
		Text     string                 `json:"text"`
		Metadata map[string]interface{} `json:"metadata"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if strings.TrimSpace(req.Text) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "text is required"})
	}

	ctx := context.Background()

	chunks := s.chunker.SplitText(req.Text)

	embeddings, err := s.embService.BatchGenerateEmbeddings(ctx, chunks)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate embeddings"})
	}

	docs := make([]models.Document, len(chunks))
	for i, chunk := range chunks {
		docs[i] = models.Document{
			Content:   chunk,
			Metadata:  req.Metadata,
			Embedding: embeddings[i],
		}
	}

	if err := s.vectorDB.UpsertDocuments(ctx, docs); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to store documents"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":     "Documents ingested successfully",
		"chunk_count": len(chunks),
	})
}

// handleQuery handles query requests
func (s *Server) handleQuery(c *fiber.Ctx) error {
	var req struct {
		Question string `json:"question"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if strings.TrimSpace(req.Question) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "question is required"})
	}

	ctx := context.Background()
	response, err := s.ragPipeline.Query(ctx, req.Question)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

// handlePDFIngest handles PDF upload and triggers processing
func (s *Server) handlePDFIngest(c *fiber.Ctx) error {
	// Get PDF file from multipart form
	file, err := c.FormFile("pdf")
	if err != nil {
		log.Printf("Failed to get file from form: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to get file"})
	}

	// Generate job ID
	jobID := uuid.New().String()

	// Save PDF to disk
	pdfPath := filepath.Join(s.uploadDir, jobID+".pdf")
	if err := c.SaveFile(file, pdfPath); err != nil {
		log.Printf("Failed to save file: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to save file"})
	}

	log.Printf("Saved PDF for job %s: %s (filename: %s)", jobID, pdfPath, file.Filename)

	// Submit job to worker (creates job in pending state)
	if err := s.worker.SubmitJob(jobID); err != nil {
		log.Printf("Failed to submit job: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to submit job"})
	}

	// Send PDF to Python service with webhook URL
	if err := s.sendToPythonService(jobID, pdfPath); err != nil {
		log.Printf("Failed to send to Python service: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to send to processing service"})
	}

	// Return 202 Accepted with job ID
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"job_id":     jobID,
		"status":     "pending",
		"message":    "PDF submitted for processing",
		"status_url": fmt.Sprintf("/api/jobs/status?job_id=%s", jobID),
	})
}

// sendToPythonService sends PDF to Python processing service with webhook callback URL
func (s *Server) sendToPythonService(jobID, pdfPath string) error {
	// Open PDF file
	file, err := os.Open(pdfPath)
	if err != nil {
		return fmt.Errorf("failed to open PDF: %w", err)
	}
	defer file.Close()

	// Create multipart form with PDF and webhook URL
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add PDF file
	part, err := writer.CreateFormFile("file", filepath.Base(pdfPath))
	if err != nil {
		return fmt.Errorf("failed to create form file: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	// Add webhook URL and job ID
	writer.WriteField("webhook_url", s.webhookURL)
	writer.WriteField("job_id", jobID)

	writer.Close()

	// Send HTTP POST to Python service using Fiber agent
	agent := fiber.Post(s.pythonServiceURL + "/extract")
	agent.Body(body.Bytes())
	agent.Set("Content-Type", writer.FormDataContentType())

	statusCode, responseBody, errs := agent.Bytes()
	if len(errs) > 0 {
		return fmt.Errorf("failed to send request: %v", errs[0])
	}

	if statusCode != fiber.StatusOK && statusCode != fiber.StatusAccepted {
		return fmt.Errorf("Python service returned error %d: %s", statusCode, string(responseBody))
	}

	log.Printf("Sent job %s to Python service, webhook URL: %s", jobID, s.webhookURL)
	return nil
}

// handleJobStatus returns job status by ID
func (s *Server) handleJobStatus(c *fiber.Ctx) error {
	jobID := c.Query("job_id")
	if jobID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing job_id parameter"})
	}

	// Query worker for job status
	job, exists := s.worker.GetJob(jobID)
	if !exists {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Job not found"})
	}

	return c.Status(fiber.StatusOK).JSON(job)
}

// handlePDFWebhook handles webhook callback from Python PDF service
func (s *Server) handlePDFWebhook(c *fiber.Ctx) error {
	// Parse webhook payload
	var payload webhookbase.PDFWebhookPayload
	if err := c.BodyParser(&payload); err != nil {
		log.Printf("Failed to decode webhook payload: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid payload"})
	}

	log.Printf("Received webhook for job %s with status %s", payload.JobID, payload.Status)

	// Convert status string to JobStatus
	var jobStatus workerbase.JobStatus
	switch payload.Status {
	case "completed":
		jobStatus = workerbase.JobStatusCompleted
	case "failed":
		jobStatus = workerbase.JobStatusFailed
	default:
		log.Printf("Unknown webhook status: %s", payload.Status)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid status"})
	}

	// Parse raw JSON payload into ParsedDocument (only for completed status)
	var parsedDoc *models.ParsedDocument
	if jobStatus == workerbase.JobStatusCompleted && len(payload.Payload) > 0 {
		doc, err := s.pdfParser.ParseFromJSON(context.Background(), payload.Payload)
		if err != nil {
			log.Printf("Failed to parse JSON payload for job %s: %v", payload.JobID, err)
			// Treat parsing failure as job failure
			jobStatus = workerbase.JobStatusFailed
			payload.Error = fmt.Sprintf("Failed to parse payload: %v", err)
		} else {
			parsedDoc = doc
		}
	}

	// Process webhook (send to worker)
	if err := s.worker.ProcessWebhook(payload.JobID, jobStatus, parsedDoc, payload.Error); err != nil {
		log.Printf("Failed to process webhook for job %s: %v", payload.JobID, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to process webhook"})
	}

	// Return success immediately (worker processes async)
	log.Printf("Webhook for job %s accepted", payload.JobID)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "accepted",
		"message": "Webhook received successfully",
	})
}
