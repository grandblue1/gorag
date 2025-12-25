package main

import (
	"log"
	"os"
	"strconv"

	"github.com/grandblue1/gorag/api"
	chunker "github.com/grandblue1/gorag/internal/chunker/implementations"
	embeddingFactory "github.com/grandblue1/gorag/internal/embedding/factory"
	llmFactory "github.com/grandblue1/gorag/internal/llm/factory"
	"github.com/grandblue1/gorag/internal/rag"
	"github.com/grandblue1/gorag/internal/vectordb/implementations"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Initialize services

	// Create Embedding Service
	embFactory := embeddingFactory.GetFactory()
	embConfig := buildEmbeddingConfig()

	embService, err := embFactory.Create(embConfig)
	if err != nil {
		log.Fatalf("Failed to initialize embedding service: %v", err)
	}

	// Create LLM Inference Service
	infFactory := llmFactory.GetFactory()
	llmConfig := buildLLMConfig()

	infService, err := infFactory.Create(llmConfig)
	if err != nil {
		log.Fatalf("Failed to initialize LLM inference service: %v", err)
	}

	vectorDB, err := implementations.NewQDrantClient(os.Getenv("QDRANT_URL"), os.Getenv("COLLECTION_NAME"))
	if err != nil {
		log.Fatalf("Failed to initialize vector database: %v", err)
	}

	ragPipeline := rag.NewRagPipeline(embService, infService, vectorDB, 5)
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

func buildEmbeddingConfig() embeddingFactory.Config {
	embeddingType := os.Getenv("EMBEDDING_SERVICE_TYPE")
	if embeddingType == "" {
		embeddingType = "onnx"
	}

	var embConfig embeddingFactory.Config
	switch embeddingType {
	case "openai":
		embConfig = embeddingFactory.NewConfigBuilder("openai").
			WithAPIKey(os.Getenv("OPENAI_API_KEY")).
			Build()
	case "openrouter":
		embConfig = embeddingFactory.NewConfigBuilder("openrouter").
			WithAPIKey(os.Getenv("OPENROUTER_API_KEY")).
			WithAppID(os.Getenv("OPENROUTER_APP_ID")).
			WithAppReference(os.Getenv("OPENROUTER_APP_REFERENCE")).
			WithModelName(os.Getenv("OPENROUTER_MODEL_NAME")).
			Build()
	case "onnx":
		modelPath := os.Getenv("ONNX_MODEL_PATH")
		if modelPath == "" {
			modelPath = "../onnx/embedding_model/model.onnx"
		}
		tokenizerPath := os.Getenv("ONNX_TOKENIZER_PATH")
		if tokenizerPath == "" {
			tokenizerPath = "../onnx/embedding_model/tokenizer.json"
		}
		poolSize := 2
		if ps := os.Getenv("ONNX_POOL_SIZE"); ps != "" {
			if p, err := strconv.Atoi(ps); err == nil {
				poolSize = p
			}
		}
		embConfig = embeddingFactory.NewConfigBuilder("onnx").
			WithModelPath(modelPath).
			WithTokenizerPath(tokenizerPath).
			WithPoolSize(poolSize).
			Build()
	default:
		log.Fatalf("Unknown embedding service type: %s", embeddingType)
	}

	return embConfig
}

func buildLLMConfig() llmFactory.Config {
	llmType := os.Getenv("LLM_SERVICE_TYPE")
	if llmType == "" {
		llmType = "openai"
	}

	var llmConfig llmFactory.Config
	switch llmType {
	case "openai":
		modelName := os.Getenv("OPENAI_LLM_MODEL")
		if modelName == "" {
			modelName = "gpt-3.5-turbo"
		}
		llmConfig = llmFactory.NewConfigBuilder("openai").
			WithAPIKey(os.Getenv("OPENAI_API_KEY")).
			WithModelName(modelName).
			Build()
	case "openrouter":
		llmConfig = llmFactory.NewConfigBuilder("openrouter").
			WithAPIKey(os.Getenv("OPENROUTER_API_KEY")).
			WithAppID(os.Getenv("OPENROUTER_APP_ID")).
			WithAppReference(os.Getenv("OPENROUTER_APP_REFERENCE")).
			WithModelName(os.Getenv("OPENROUTER_LLM_MODEL")).
			Build()
	case "ollama":
		host := os.Getenv("OLLAMA_HOST")
		if host == "" {
			host = "localhost:11434"
		}
		llmConfig = llmFactory.NewConfigBuilder("ollama").
			WithHost(host).
			WithModelName(os.Getenv("OLLAMA_MODEL")).
			Build()
	default:
		log.Fatalf("Unknown LLM service type: %s", llmType)
	}

	return llmConfig
}
