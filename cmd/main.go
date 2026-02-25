package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/grandblue1/gorag/api"
	augmenterBase "github.com/grandblue1/gorag/internal/augmenter/base"
	augmenterFactory "github.com/grandblue1/gorag/internal/augmenter/factory"
	chunker "github.com/grandblue1/gorag/internal/chunker/implementations"
	embeddingBase "github.com/grandblue1/gorag/internal/embedding/base"
	embeddingFactory "github.com/grandblue1/gorag/internal/embedding/factory"
	indexerBase "github.com/grandblue1/gorag/internal/indexer/base"
	indexerFactory "github.com/grandblue1/gorag/internal/indexer/factory"
	"github.com/grandblue1/gorag/internal/interceptors"
	llmBase "github.com/grandblue1/gorag/internal/llm/base"
	llmFactory "github.com/grandblue1/gorag/internal/llm/factory"
	loaderBase "github.com/grandblue1/gorag/internal/loader/base"
	loaderFactory "github.com/grandblue1/gorag/internal/loader/factory"
	parserimpls "github.com/grandblue1/gorag/internal/parser/implementations"
	"github.com/grandblue1/gorag/internal/rag"
	retrieverBase "github.com/grandblue1/gorag/internal/retriever/base"
	retrieverFactory "github.com/grandblue1/gorag/internal/retriever/factory"
	vectordbBase "github.com/grandblue1/gorag/internal/vectordb/base"
	vectordbFactory "github.com/grandblue1/gorag/internal/vectordb/factory"
	workerbase "github.com/grandblue1/gorag/internal/worker/base"
	workerimpls "github.com/grandblue1/gorag/internal/worker/implementations"
	"github.com/grandblue1/gorag/internal/worker/processor"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// Services holds all initialized services for centralized management
type Services struct {
	Embedding   embeddingBase.EmbeddingService
	VectorDB    vectordbBase.VectorDBService
	Indexer     indexerBase.IndexerService
	Retriever   retrieverBase.RetrieverService
	Augmenter   augmenterBase.AugmenterService
	Generator   llmBase.InferenceService
	Loader      loaderBase.LoaderService
	Chunker     *chunker.TextSplitter
	RAGPipeline *rag.RAGPipeline
	Worker      workerbase.Worker
}

// Close closes all services in reverse order of initialization
func (s *Services) Close() {
	log.Println("Shutting down services...")

	// Stop worker first (if exists)
	if s.Worker != nil {
		s.Worker.Stop()
	}

	// Close indexer (if exists)
	if s.Indexer != nil {
		if err := s.Indexer.Close(context.Background()); err != nil {
			log.Printf("Error closing indexer: %v", err)
		}
	}

	// Close vector database
	if s.VectorDB != nil {
		if err := s.VectorDB.Close(); err != nil {
			log.Printf("Error closing vector database: %v", err)
		}
	}

	// Close embedding service
	if s.Embedding != nil {
		if err := s.Embedding.Close(); err != nil {
			log.Printf("Error closing embedding service: %v", err)
		}
	}

	log.Println("All services shut down successfully")
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}
	port := getPort()

	// Initialize all services
	services := &Services{}
	defer services.Close()

	services.Embedding = initializeEmbeddingService()
	services.VectorDB = initializeVectorDB()
	services.Indexer = initializeIndexer()
	services.Retriever = initializeRetriever(services.Embedding, services.VectorDB, services.Indexer)
	services.Augmenter = initializeAugmenter()
	services.Generator = initializeGenerator()
	services.Loader = initializeLoader(services.VectorDB, services.Indexer)
	services.Chunker = initializeChunker()
	services.RAGPipeline = initializeRAGPipeline(services.Retriever, services.Augmenter, services.Generator)

	// Create server
	server := api.NewServer(services.RAGPipeline, services.Embedding, services.VectorDB, services.Chunker)

	// Initialize PDF ingestion
	services.Worker = initializePDFIngestion(server, port, services)

	// Start server
	startServer(server, port)
}

// Service initialization functions

func initializeEmbeddingService() embeddingBase.EmbeddingService {
	log.Println("Initializing embedding service...")
	factory := embeddingFactory.GetFactory()
	config := buildEmbeddingConfig()

	service, err := factory.Create(config)
	if err != nil {
		log.Fatalf("Failed to initialize embedding service: %v", err)
	}

	log.Println("✓ Embedding service initialized")
	return service
}

func initializeVectorDB() vectordbBase.VectorDBService {
	log.Println("Initializing vector database...")
	factory := vectordbFactory.GetFactory()
	config := buildVectorDBConfig()

	db, err := factory.Create(config)
	if err != nil {
		log.Fatalf("Failed to initialize vector database: %v", err)
	}

	log.Println("✓ Vector database initialized")
	return db
}

func initializeIndexer() indexerBase.IndexerService {
	retrieverType := os.Getenv("RETRIEVER_TYPE")
	if retrieverType == "" {
		retrieverType = "vector"
	}

	// Only initialize indexer for keyword/hybrid retriever
	if retrieverType != "keyword" && retrieverType != "hybrid" {
		return nil
	}

	log.Println("Initializing indexer service...")
	factory := indexerFactory.GetFactory()
	config := buildIndexerConfig()

	indexer, err := factory.Create(config)
	if err != nil {
		log.Fatalf("Failed to initialize indexer service: %v", err)
	}

	log.Println("✓ Indexer service initialized")
	return indexer
}

func initializeRetriever(embService embeddingBase.EmbeddingService, vectorDB vectordbBase.VectorDBService, indexer indexerBase.IndexerService) retrieverBase.RetrieverService {
	log.Println("Initializing retriever service...")
	factory := retrieverFactory.GetFactory()

	retrieverType := os.Getenv("RETRIEVER_TYPE")
	if retrieverType == "" {
		retrieverType = "vector"
	}

	config := buildRetrieverConfig(embService, vectorDB, indexer, retrieverType)

	retriever, err := factory.Create(config)
	if err != nil {
		log.Fatalf("Failed to initialize retriever service: %v", err)
	}

	log.Printf("✓ Retriever service initialized (type: %s)", retrieverType)
	return retriever
}

func initializeAugmenter() augmenterBase.AugmenterService {
	log.Println("Initializing augmenter service...")
	factory := augmenterFactory.GetFactory()
	config := buildAugmenterConfig()

	augmenter, err := factory.Create(config)
	if err != nil {
		log.Fatalf("Failed to initialize augmenter service: %v", err)
	}

	log.Println("✓ Augmenter service initialized")
	return augmenter
}

func initializeGenerator() llmBase.InferenceService {
	log.Println("Initializing LLM inference service...")
	factory := llmFactory.GetFactory()
	config := buildLLMConfig()

	generator, err := factory.Create(config)
	if err != nil {
		log.Fatalf("Failed to initialize LLM inference service: %v", err)
	}

	log.Println("✓ LLM inference service initialized")
	return generator
}

func initializeRAGPipeline(retriever retrieverBase.RetrieverService, augmenter augmenterBase.AugmenterService, generator llmBase.InferenceService) *rag.RAGPipeline {
	log.Println("Initializing RAG pipeline...")
	pipeline := rag.NewRagPipeline(retriever, augmenter, generator, 5)
	log.Println("✓ RAG pipeline initialized")
	return pipeline
}

func initializeLoader(vectorDB vectordbBase.VectorDBService, indexer indexerBase.IndexerService) loaderBase.LoaderService {
	log.Println("Initializing loader service...")
	factory := loaderFactory.GetFactory()

	// Use LOADER_TYPE env variable for loader configuration
	loaderType := os.Getenv("LOADER_TYPE")
	if loaderType == "" {
		// Default to retriever type for backward compatibility
		retrieverType := os.Getenv("RETRIEVER_TYPE")
		if retrieverType == "" {
			retrieverType = "vector"
		}

		switch retrieverType {
		case "vector":
			loaderType = "qdrant_loader"
		case "keyword":
			loaderType = "elastic_loader"
		case "hybrid":
			loaderType = "regular_loader"
		}
	}

	var config loaderFactory.Config
	switch loaderType {
	case "qdrant_loader":
		// Only Qdrant
		config = loaderFactory.NewConfigBuilder("qdrant_loader").
			WithVectorDBService(vectorDB).
			Build()
	case "elastic_loader":
		// Only Elasticsearch
		config = loaderFactory.NewConfigBuilder("elastic_loader").
			WithIndexerService(indexer).
			Build()
	case "regular_loader":
		// Both Qdrant and Elasticsearch
		config = loaderFactory.NewConfigBuilder("regular_loader").
			WithVectorDBService(vectorDB).
			WithIndexerService(indexer).
			Build()
	default:
		log.Fatalf("Unknown loader type: %s", loaderType)
	}

	loader, err := factory.Create(config)
	if err != nil {
		log.Fatalf("Failed to initialize loader service: %v", err)
	}

	log.Printf("✓ Loader service initialized (type: %s)", loaderType)
	return loader
}

func initializeChunker() *chunker.TextSplitter {
	log.Println("Initializing chunker service...")

	chunkSize := 500
	if cs := os.Getenv("CHUNK_SIZE"); cs != "" {
		if size, err := strconv.Atoi(cs); err == nil && size > 0 {
			chunkSize = size
		}
	}

	chunkOverlap := 50
	if co := os.Getenv("CHUNK_OVERLAP"); co != "" {
		if overlap, err := strconv.Atoi(co); err == nil && overlap >= 0 {
			chunkOverlap = overlap
		}
	}

	textSplitter := chunker.NewTextSplitter(chunkSize, chunkOverlap)
	log.Printf("✓ Chunker service initialized (size: %d, overlap: %d)", chunkSize, chunkOverlap)
	return textSplitter
}

func initializePDFIngestion(server *api.Server, port int, services *Services) workerbase.Worker {
	if os.Getenv("ENABLE_PDF_INGESTION") != "true" {
		return nil
	}

	log.Println("Initializing PDF ingestion components...")

	pythonServiceURL := os.Getenv("PYTHON_SERVICE_URL")
	if pythonServiceURL == "" {
		pythonServiceURL = "http://localhost:8000"
	}

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}

	workerCount := 4
	if wc := os.Getenv("WORKER_COUNT"); wc != "" {
		if count, err := strconv.Atoi(wc); err == nil && count > 0 {
			workerCount = count
		}
	}

	// Create shared document processor
	proc := processor.NewDocumentProcessor(services.Embedding, services.Loader, services.Chunker)

	// Select worker type
	workerType := os.Getenv("WORKER_TYPE")
	if workerType == "" {
		workerType = "memory"
	}

	var worker workerbase.Worker
	switch workerType {
	case "postgres":
		postgresURL := os.Getenv("POSTGRES_URL")
		if postgresURL == "" {
			log.Fatal("POSTGRES_URL is required when WORKER_TYPE=postgres")
		}

		pool, err := pgxpool.New(context.Background(), postgresURL)
		if err != nil {
			log.Fatalf("Failed to create pgxpool: %v", err)
		}

		parser := parserimpls.NewParser()
		pgWorker := workerimpls.NewPostgresWorker(pool, postgresURL, workerCount, parser, proc)
		pgWorker.Start()
		worker = pgWorker

		log.Printf("  Worker type: postgres (LISTEN/NOTIFY)")
	default:
		memWorker := workerimpls.NewInMemoryWorker(workerCount, proc)
		memWorker.Start()
		worker = memWorker

		log.Printf("  Worker type: memory")
	}

	// Construct webhook URL
	webhookURL := os.Getenv("WEBHOOK_URL")
	if webhookURL == "" {
		webhookURL = fmt.Sprintf("http://localhost:%d/webhook/pdf-processed", port)
	}

	server.SetPDFIngestion(worker, pythonServiceURL, webhookURL, uploadDir)

	log.Printf("✓ PDF ingestion initialized")
	log.Printf("  Workers: %d", workerCount)
	log.Printf("  Python service: %s", pythonServiceURL)
	log.Printf("  Webhook URL: %s", webhookURL)
	log.Printf("  Upload directory: %s", uploadDir)

	return worker
}

func getPort() int {
	port := 8080
	if envPort := os.Getenv("PORT"); envPort != "" {
		if p, err := strconv.Atoi(envPort); err == nil {
			port = p
		}
	}
	return port
}

func startServer(server *api.Server, port int) {
	fiberServer := api.NewFiberServer(port, server)
	fiberServer.Use(interceptors.PanicInterceptor())
	fiberServer.RegisterRoutes()

	log.Printf("Starting server on port %d...", port)
	if err := fiberServer.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// Configuration builders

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

func buildRetrieverConfig(embService embeddingBase.EmbeddingService, vectorDB vectordbBase.VectorDBService, indexer indexerBase.IndexerService, retrieverType string) retrieverFactory.Config {
	builder := retrieverFactory.NewConfigBuilder().
		SetServiceType(retrieverType)

	// Add embedding service and vector DB for vector and hybrid retrievers
	if retrieverType == "vector" || retrieverType == "hybrid" {
		builder.SetEmbeddingService(embService).
			SetVectordbService(vectorDB)
	}

	// Add indexer service for keyword and hybrid retrievers
	if retrieverType == "keyword" || retrieverType == "hybrid" {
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
