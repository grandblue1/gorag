package main

import (
	"log"
	"os"
	"strconv"

	"github.com/grandblue1/gorag/api"
	augmenterFactory "github.com/grandblue1/gorag/internal/augmenter/factory"
	chunker "github.com/grandblue1/gorag/internal/chunker/implementations"
	embeddingBase "github.com/grandblue1/gorag/internal/embedding/base"
	embeddingFactory "github.com/grandblue1/gorag/internal/embedding/factory"
	indexerFactory "github.com/grandblue1/gorag/internal/indexer/factory"
	llmFactory "github.com/grandblue1/gorag/internal/llm/factory"
	"github.com/grandblue1/gorag/internal/rag"
	retrieverFactory "github.com/grandblue1/gorag/internal/retriever/factory"
	vectordbBase "github.com/grandblue1/gorag/internal/vectordb/base"
	vectordbFactory "github.com/grandblue1/gorag/internal/vectordb/factory"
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

	// Create Vector Database using factory
	vdbFactory := vectordbFactory.GetFactory()
	vdbConfig := buildVectorDBConfig()

	vectorDB, err := vdbFactory.Create(vdbConfig)
	if err != nil {
		log.Fatalf("Failed to initialize vector database: %v", err)
	}

	// Create Retriever Service
	retFactory := retrieverFactory.GetFactory()
	retConfig := buildRetrieverConfig(embService, vectorDB)

	retriever, err := retFactory.Create(retConfig)
	if err != nil {
		log.Fatalf("Failed to initialize retriever service: %v", err)
	}

	// Create Augmenter Service
	augFactory := augmenterFactory.GetFactory()
	augConfig := buildAugmenterConfig()

	augmenter, err := augFactory.Create(augConfig)
	if err != nil {
		log.Fatalf("Failed to initialize augmenter service: %v", err)
	}

	// Create LLM Inference Service (Generator)
	infFactory := llmFactory.GetFactory()
	llmConfig := buildLLMConfig()

	generator, err := infFactory.Create(llmConfig)
	if err != nil {
		log.Fatalf("Failed to initialize LLM inference service: %v", err)
	}

	// Create RAG Pipeline with three abstractions
	ragPipeline := rag.NewRagPipeline(retriever, augmenter, generator, 5)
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
		embConfig = embeddingFactory.NewConfigBuilder("onnx").
			WithModelPath(modelPath).
			WithTokenizerPath(tokenizerPath).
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

func buildRetrieverConfig(embService embeddingBase.EmbeddingService, vectorDB vectordbBase.VectorDBService) retrieverFactory.Config {
	retrieverType := os.Getenv("RETRIEVER_TYPE")
	if retrieverType == "" {
		retrieverType = "vector"
	}

	builder := retrieverFactory.NewConfigBuilder().
		SetServiceType(retrieverType)

	// Add embedding service and vector DB for vector and hybrid retrievers
	if retrieverType == "vector" || retrieverType == "hybrid" {
		builder.SetEmbeddingService(embService).
			SetVectordbService(vectorDB)
	}

	// Add indexer service for keyword and hybrid retrievers
	if retrieverType == "keyword" || retrieverType == "hybrid" {
		indexerConfig := buildIndexerConfig()
		idxFactory := indexerFactory.GetFactory()
		indexer, err := idxFactory.Create(indexerConfig)
		if err != nil {
			log.Fatalf("Failed to create indexer service for retriever: %v", err)
		}

		builder.SetIndexerService(indexer)
	}

	// Set RRF K parameter for hybrid retriever
	if retrieverType == "hybrid" {
		k := 60.0
		if kStr := os.Getenv("RETRIEVER_RRF_K"); kStr != "" {
			if parsedK, err := strconv.ParseFloat(kStr, 64); err == nil {
				k = parsedK
			}
		}
		builder.SetK(k)
	}

	// Set score threshold for vector/hybrid retrievers
	if retrieverType == "vector" || retrieverType == "hybrid" {
		scoreThreshold := float32(0.3) // Default 30% similarity
		if thresholdStr := os.Getenv("RETRIEVER_SCORE_THRESHOLD"); thresholdStr != "" {
			if parsedThreshold, err := strconv.ParseFloat(thresholdStr, 32); err == nil {
				scoreThreshold = float32(parsedThreshold)
			}
		}
		builder.SetScoreThreshold(scoreThreshold)
	}

	return builder.Build()
}

func buildIndexerConfig() indexerFactory.Config {
	return indexerFactory.NewConfigBuilder("elasticsearch").
		WithAddress(os.Getenv("ELASTICSEARCH_URL")).
		WithUsername(os.Getenv("ELASTICSEARCH_USERNAME")).
		WithPassword(os.Getenv("ELASTICSEARCH_PASSWORD")).
		WithIndex(os.Getenv("ELASTICSEARCH_INDEX")).
		Build()
}

func buildAugmenterConfig() augmenterFactory.Config {
	augmenterType := os.Getenv("AUGMENTER_TYPE")
	if augmenterType == "" {
		augmenterType = "basic"
	}

	builder := augmenterFactory.NewConfigBuilder().
		ServiceType(augmenterType)

	// Allow custom system prompt if provided
	if systemPrompt := os.Getenv("AUGMENTER_SYSTEM_PROMPT"); systemPrompt != "" {
		builder.SystemPrompt(systemPrompt)
	}

	return builder.Build()
}

func buildVectorDBConfig() vectordbFactory.Config {
	vectorDBType := os.Getenv("VECTORDB_TYPE")
	if vectorDBType == "" {
		vectorDBType = "qdrant"
	}

	return vectordbFactory.NewConfigBuilder(vectorDBType).
		WithAddress(os.Getenv("QDRANT_URL")).
		WithCollectionName(os.Getenv("COLLECTION_NAME")).
		Build()
}
