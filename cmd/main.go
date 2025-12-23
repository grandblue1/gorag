package main

import (
	"log"
	"os"
	"strconv"

	"github.com/grandblue1/gorag/api"
	"github.com/grandblue1/gorag/internal/chunker"
	"github.com/grandblue1/gorag/internal/embedding"
	"github.com/grandblue1/gorag/internal/rag"
	"github.com/grandblue1/gorag/internal/vectordb"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Initialize services
	//embService := embedding.NewOpenAIEmbeddings(os.Getenv("OPENAPI_API_KEY"))
	//embService := embedding.NewOpenRouterEmbeddings(os.Getenv("OPENROUTER_API_KEY"), "my-app-id", "localhost", "openai/text-embedding-3-small")
	embService, err := embedding.NewOnnxEmbeddings("../onnx/embedding_model/model.onnx", "../onnx/embedding_model/tokenizer.json")
	vectorDB, err := vectordb.NewQDrantClient(os.Getenv("QDRANT_URL"), os.Getenv("COLLECTION_NAME"))
	if err != nil {
		log.Fatalf("Failed to initialize vector database: %v", err)
	}

	ragPipeline := rag.NewRagPipeline(embService, vectorDB, os.Getenv("OPENROUTER_API_KEY"), 5)
	textSplitter := chunker.NewTextSplitter(500, 50)

	server := api.NewServer(ragPipeline, embService, vectorDB, textSplitter)

	port := 8080
	if envPort := os.Getenv("PORT"); envPort != "" {
		if p, err := strconv.Atoi(envPort); err == nil {
			port = p
		}
	}

	fiberServer := api.NewFiberServer(port, server)
	fiberServer.RegisterRoutes()

	if err := fiberServer.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
