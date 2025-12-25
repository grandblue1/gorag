package api

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	chunker "github.com/grandblue1/gorag/internal/chunker/implementations"
	embeddingBase "github.com/grandblue1/gorag/internal/embedding/base"
	"github.com/grandblue1/gorag/internal/rag"
	vectordbBase "github.com/grandblue1/gorag/internal/vectordb/base"
	"github.com/grandblue1/gorag/pkg/models"
)

type Server struct {
	ragPipeline *rag.RAGPipeline
	embService  embeddingBase.EmbeddingService
	vectorDB    vectordbBase.VectorDBService
	chunker     *chunker.TextSplitter
}

func NewServer(rp *rag.RAGPipeline, emb embeddingBase.EmbeddingService, vdb vectordbBase.VectorDBService, splitter *chunker.TextSplitter) *Server {
	return &Server{
		ragPipeline: rp,
		embService:  emb,
		vectorDB:    vdb,
		chunker:     splitter,
	}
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

func (fs *FiberServer) RegisterRoutes() {
	if fs.app == nil {
		fs.app = fiber.New()
	}

	fs.app.Post("/ingest", fs.server.handleIngest)
	fs.app.Post("/query", fs.server.handleQuery)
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
