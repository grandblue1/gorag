Project Summary: GoRAG - Multimodal RAG System in Go

Overview

GoRAG is a production-grade Retrieval-Augmented Generation (RAG) system written in Go, designed for multimodal document processing (PDFs with text, tables, and images). It features async webhook-based PDF ingestion, hybrid    
search (vector + keyword), and a clean factory-pattern architecture.
                                                                                                                                                                                                                                    
---                                                                                                                                                                                                                               
Architecture

┌─────────────────────────────────────────────────────────────────────────────┐                                                                                                                                                   
│                              GoRAG Architecture                              │                                                                                                                                                  
├─────────────────────────────────────────────────────────────────────────────┤                                                                                                                                                   
│                                                                              │                                                                                                                                                  
│  ┌──────────────┐     ┌──────────────────┐     ┌──────────────────────────┐ │                                                                                                                                                   
│  │  REST API    │────▶│  PDF Ingestion   │────▶│  Python PDF Service      │ │                                                                                                                                                   
│  │  (Fiber v2)  │     │  POST /ingest    │     │  (pypdfium2/pypdf)       │ │                                                                                                                                                   
│  └──────────────┘     └──────────────────┘     └──────────────────────────┘ │                                                                                                                                                   
│         │                     │                          │                   │                                                                                                                                                  
│         │                     │ 202 Accepted             │ Webhook callback  │                                                                                                                                                  
│         │                     │ + job_id                 ▼                   │                                                                                                                                                  
│         │                     │                 ┌──────────────────────────┐ │                                                                                                                                                  
│         │                     │                 │  Webhook Handler         │ │                                                                                                                                                  
│         │                     │                 │  POST /webhook/pdf       │ │                                                                                                                                                  
│         │                     │                 └──────────────────────────┘ │                                                                                                                                                  
│         │                     │                          │                   │                                                                                                                                                  
│         │                     │                          ▼                   │                                                                                                                                                  
│         │                     │                 ┌──────────────────────────┐ │                                                                                                                                                  
│         │                     │                 │  Worker Pool (N workers) │ │                                                                                                                                                  
│         │                     │                 │  - Process text chunks   │ │                                                                                                                                                  
│         │                     │                 │  - Process tables        │ │                                                                                                                                                  
│         │                     │                 │  - Process images (TODO) │ │                                                                                                                                                  
│         │                     │                 └──────────────────────────┘ │                                                                                                                                                  
│         │                     │                          │                   │                                                                                                                                                  
│         ▼                     ▼                          ▼                   │                                                                                                                                                  
│  ┌──────────────────────────────────────────────────────────────────────┐   │                                                                                                                                                   
│  │                         Core Services                                 │   │                                                                                                                                                  
│  ├──────────────────────────────────────────────────────────────────────┤   │                                                                                                                                                   
│  │  Embedding    │  VectorDB   │  Indexer      │  Retriever  │  LLM     │   │                                                                                                                                                   
│  │  (Ollama)     │  (Qdrant)   │ (Elasticsearch)│  (Hybrid)   │ (Ollama) │   │                                                                                                                                                  
│  └──────────────────────────────────────────────────────────────────────┘   │                                                                                                                                                   
│                                    │                                         │                                                                                                                                                  
│                                    ▼                                         │                                                                                                                                                  
│                         ┌──────────────────────┐                            │                                                                                                                                                   
│                         │    RAG Pipeline      │                            │                                                                                                                                                   
│                         │  Retrieve→Augment→   │                            │                                                                                                                                                   
│                         │  Generate            │                            │                                                                                                                                                   
│                         └──────────────────────┘                            │                                                                                                                                                   
└─────────────────────────────────────────────────────────────────────────────┘
                                                                                                                                                                                                                                    
---                                                                                                                                                                                                                               
Project Structure

/home/grandblue/Projects/Golang/rag/                                                                                                                                                                                              
├── cmd/                                                                                                                                                                                                                          
│   └── main.go                    # Entry point, service initialization, Services struct                                                                                                                                         
├── api/                                                                                                                                                                                                                          
│   └── rest.go                    # Fiber HTTP handlers (RAG, PDF ingestion, webhooks)                                                                                                                                           
├── internal/                                                                                                                                                                                                                     
│   ├── augmenter/                 # Context augmentation for LLM prompts                                                                                                                                                         
│   │   ├── base/base.go           # AugmenterService interface                                                                                                                                                                   
│   │   ├── factory/               # Factory pattern                                                                                                                                                                              
│   │   └── implementations/       # Prompt builders                                                                                                                                                                              
│   ├── chunker/                                                                                                                                                                                                                  
│   │   └── implementations/       # TextSplitter (configurable size/overlap)                                                                                                                                                     
│   ├── embedding/                 # Text → Vector embeddings                                                                                                                                                                     
│   │   ├── base/base.go           # EmbeddingService interface                                                                                                                                                                   
│   │   ├── factory/               # Factory pattern                                                                                                                                                                              
│   │   └── implementations/       # Ollama embeddings                                                                                                                                                                            
│   ├── indexer/                   # Full-text search indexing                                                                                                                                                                    
│   │   ├── base/base.go           # IndexerService interface (with Close())                                                                                                                                                      
│   │   ├── factory/               # Factory pattern                                                                                                                                                                              
│   │   └── implementations/                                                                                                                                                                                                      
│   │       └── elasticsearch.go   # Elasticsearch v9 integration                                                                                                                                                                 
│   ├── llm/                       # LLM inference                                                                                                                                                                                
│   │   ├── base/base.go           # InferenceService interface                                                                                                                                                                   
│   │   ├── factory/               # Factory pattern                                                                                                                                                                              
│   │   └── implementations/       # Ollama LLM                                                                                                                                                                                   
│   ├── loader/                    # Document loading/indexing                                                                                                                                                                    
│   │   ├── base/base.go           # LoaderService interface                                                                                                                                                                      
│   │   ├── factory/               # Factory with Config builder                                                                                                                                                                  
│   │   └── implementations/                                                                                                                                                                                                      
│   │       ├── elastic.go         # Index to Elasticsearch only                                                                                                                                                                  
│   │       ├── qdrant.go          # Index to Qdrant only                                                                                                                                                                         
│   │       └── regular.go         # Index to both (hybrid)                                                                                                                                                                       
│   ├── parser/                    # Document parsing                                                                                                                                                                             
│   │   └── implementations/                                                                                                                                                                                                      
│   │       └── pdf_parser.go      # Parse JSON from Python service                                                                                                                                                               
│   ├── rag/                                                                                                                                                                                                                      
│   │   └── pipeline.go            # RAGPipeline (Retrieve→Augment→Generate)                                                                                                                                                      
│   ├── retriever/                 # Document retrieval                                                                                                                                                                           
│   │   ├── base/base.go           # RetrieverService interface                                                                                                                                                                   
│   │   ├── factory/               # Factory pattern                                                                                                                                                                              
│   │   └── implementations/                                                                                                                                                                                                      
│   │       ├── VectorRetriever.go # Semantic search (Qdrant)                                                                                                                                                                     
│   │       ├── KeywordRetriever.go# BM25 search (Elasticsearch)                                                                                                                                                                  
│   │       └── HybridRetriever.go # Combined (RRF fusion)                                                                                                                                                                        
│   ├── vectordb/                  # Vector database                                                                                                                                                                              
│   │   ├── base/base.go           # VectorDBService interface (with Close())                                                                                                                                                     
│   │   ├── factory/               # Factory pattern                                                                                                                                                                              
│   │   └── implementations/       # Qdrant integration                                                                                                                                                                           
│   ├── webhook/                                                                                                                                                                                                                  
│   │   └── base/base.go           # PDFWebhookPayload model                                                                                                                                                                      
│   └── worker/                    # Async job processing                                                                                                                                                                         
│       ├── base/base.go           # Worker interface, Job model, JobStatus                                                                                                                                                       
│       └── implementations/                                                                                                                                                                                                      
│           └── memory.go          # InMemoryWorker with WaitGroup                                                                                                                                                                
├── pkg/                                                                                                                                                                                                                          
│   ├── factory/                   # Generic factory base                                                                                                                                                                         
│   └── models/                                                                                                                                                                                                                   
│       └── document.go            # Document, ParsedDocument, DocumentType                                                                                                                                                       
├── python/                        # Python PDF parsing service                                                                                                                                                                   
│   └── ...                        # pypdfium2/pypdf (BSD licensed)                                                                                                                                                               
└── docker-compose.yml             # Qdrant, Elasticsearch, Ollama
                                                                                                                                                                                                                                    
---                                                                                                                                                                                                                               
Core Components

1. Services Struct (cmd/main.go)

Centralized service management with single defer services.Close():                                                                                                                                                                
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

2. Document Model (pkg/models/document.go)

type DocumentType string                                                                                                                                                                                                          
const (                                                                                                                                                                                                                           
DocumentTypeText  DocumentType = "text"                                                                                                                                                                                       
DocumentTypeTable DocumentType = "table"                                                                                                                                                                                      
DocumentTypeImage DocumentType = "image"                                                                                                                                                                                      
)

type Document struct {                                                                                                                                                                                                            
ID        string                 // Unique ID (e.g., "job123_text_chunk_0")                                                                                                                                                   
ParentID  string                 // Links to parent document                                                                                                                                                                  
Type      DocumentType           // text | table | image                                                                                                                                                                      
Content   string                 // Text content or table markdown                                                                                                                                                            
ImageURL  string                 // For images: storage path                                                                                                                                                                  
Metadata  map[string]interface{} // page_number, source_type, etc.                                                                                                                                                            
Embedding []float32              // Vector embedding                                                                                                                                                                          
}

type ParsedDocument struct {                                                                                                                                                                                                      
DocumentID string                                                                                                                                                                                                             
Pages      []PageContent                                                                                                                                                                                                      
Metadata   map[string]interface{}                                                                                                                                                                                             
}

type PageContent struct {                                                                                                                                                                                                         
PageNumber int                                                                                                                                                                                                                
Text       string                                                                                                                                                                                                             
Images     []ExtractedImage                                                                                                                                                                                                   
Tables     []ExtractedTable                                                                                                                                                                                                   
}

3. Worker Processing Pipeline (internal/worker/implementations/memory.go)

func (w *InMemoryWorker) processTask(workerID int, task ProcessTask) {                                                                                                                                                            
// Step 1: Process text → chunk → embed → Documents (type: Text)                                                                                                                                                              
textDocs := w.processTextChunks(ctx, workerID, task.Result)

      // Step 2: Process tables → markdown → embed → Documents (type: Table)                                                                                                                                                        
      tableDocs := w.processTables(ctx, workerID, task.Result)                                                                                                                                                                      
                                                                                                                                                                                                                                    
      // Step 3: Process images (placeholder for vision model integration)                                                                                                                                                          
      imageDocs := w.processImages(ctx, workerID, task.Result)                                                                                                                                                                      
                                                                                                                                                                                                                                    
      // Step 4: Index all via Loader (Qdrant, Elasticsearch, or both)                                                                                                                                                              
      w.loader.IndexDocuments(ctx, allDocs)                                                                                                                                                                                         
}

4. Loader System (internal/loader/)

- QdrantLoader: Vector DB only (semantic search)
- ElasticLoader: Elasticsearch only (keyword/BM25)
- RegularLoader: Both (hybrid search)

5. Retriever System (internal/retriever/)

- VectorRetriever: Semantic similarity via Qdrant
- KeywordRetriever: BM25 via Elasticsearch
- HybridRetriever: Reciprocal Rank Fusion (RRF) of both

  ---                                                                                                                                                                                                                               
Key Features                                                                                                                                                                                                                      
┌───────────────────────┬────────────────────────────────────────────────────────────────────────────────────────┐                                                                                                                
│        Feature        │                                     Implementation                                     │                                                                                                                
├───────────────────────┼────────────────────────────────────────────────────────────────────────────────────────┤                                                                                                                
│ Async PDF Processing  │ Webhook-based: Upload → 202 + job_id → Python parses → Webhook callback → Worker queue │                                                                                                                
├───────────────────────┼────────────────────────────────────────────────────────────────────────────────────────┤                                                                                                                
│ Multi-Document Types  │ Text chunks, Tables (markdown), Images (TODO)                                          │                                                                                                                
├───────────────────────┼────────────────────────────────────────────────────────────────────────────────────────┤                                                                                                                
│ Hybrid Search         │ Vector (semantic) + Keyword (BM25) with RRF fusion                                     │                                                                                                                
├───────────────────────┼────────────────────────────────────────────────────────────────────────────────────────┤                                                                                                                
│ Graceful Shutdown     │ WaitGroup in worker, centralized Close() in Services                                   │                                                                                                                
├───────────────────────┼────────────────────────────────────────────────────────────────────────────────────────┤                                                                                                                
│ Factory Pattern       │ All services use factory with config builders                                          │                                                                                                                
├───────────────────────┼────────────────────────────────────────────────────────────────────────────────────────┤                                                                                                                
│ Resource Management   │ Only resource owners (Embedding, VectorDB, Indexer) have Close()                       │                                                                                                                
├───────────────────────┼────────────────────────────────────────────────────────────────────────────────────────┤                                                                                                                
│ Configurable Chunking │ CHUNK_SIZE, CHUNK_OVERLAP env vars                                                     │                                                                                                                
└───────────────────────┴────────────────────────────────────────────────────────────────────────────────────────┘
  ---                                                                                                                                                                                                                               
Environment Configuration

# Core Services
EMBEDDING_MODEL=nomic-embed-text                                                                                                                                                                                                  
LLM_MODEL=llama3.2                                                                                                                                                                                                                
OLLAMA_URL=http://localhost:11434

# Vector DB (Qdrant)
QDRANT_HOST=localhost                                                                                                                                                                                                             
QDRANT_PORT=6334                                                                                                                                                                                                                  
QDRANT_COLLECTION=documents

# Search (Elasticsearch)
ELASTICSEARCH_ADDRESS=http://localhost:9200                                                                                                                                                                                       
ELASTICSEARCH_USERNAME=elastic                                                                                                                                                                                                    
ELASTICSEARCH_PASSWORD=password                                                                                                                                                                                                   
ELASTICSEARCH_INDEX=documents

# Retrieval
RETRIEVER_TYPE=hybrid  # vector | keyword | hybrid

# Loader
LOADER_TYPE=regular_loader  # qdrant_loader | elastic_loader | regular_loader

# Chunking
CHUNK_SIZE=500                                                                                                                                                                                                                    
CHUNK_OVERLAP=50

# PDF Ingestion
ENABLE_PDF_INGESTION=true                                                                                                                                                                                                         
PYTHON_SERVICE_URL=http://localhost:8000                                                                                                                                                                                          
WEBHOOK_URL=http://localhost:8080/webhook/pdf-processed                                                                                                                                                                           
WORKER_COUNT=4                                                                                                                                                                                                                    
UPLOAD_DIR=./uploads
                                                                                                                                                                                                                                    
---                                                                                                                                                                                                                               
API Endpoints                                                                                                                                                                                                                     
┌────────┬────────────────────────┬────────────────────────────────────────────────┐                                                                                                                                              
│ Method │        Endpoint        │                  Description                   │                                                                                                                                              
├────────┼────────────────────────┼────────────────────────────────────────────────┤                                                                                                                                              
│ POST   │ /query                 │ RAG query (retrieve + augment + generate)      │                                                                                                                                              
├────────┼────────────────────────┼────────────────────────────────────────────────┤                                                                                                                                              
│ POST   │ /embed                 │ Generate embeddings for text                   │                                                                                                                                              
├────────┼────────────────────────┼────────────────────────────────────────────────┤                                                                                                                                              
│ POST   │ /index                 │ Index documents directly                       │                                                                                                                                              
├────────┼────────────────────────┼────────────────────────────────────────────────┤                                                                                                                                              
│ POST   │ /ingest/pdf            │ Upload PDF → async processing → returns job_id │                                                                                                                                              
├────────┼────────────────────────┼────────────────────────────────────────────────┤                                                                                                                                              
│ GET    │ /ingest/status/:jobId  │ Check PDF processing status                    │                                                                                                                                              
├────────┼────────────────────────┼────────────────────────────────────────────────┤                                                                                                                                              
│ POST   │ /webhook/pdf-processed │ Webhook for Python service callback            │                                                                                                                                              
└────────┴────────────────────────┴────────────────────────────────────────────────┘
  ---                                                                                                                                                                                                                               
Document Hierarchy (After PDF Processing)

PDF Upload (job_uuid: "abc123")                                                                                                                                                                                                   
├── Text Chunks                                                                                                                                                                                                                   
│   ├── abc123_text_chunk_0 (ParentID: abc123, Type: text)                                                                                                                                                                        
│   ├── abc123_text_chunk_1                                                                                                                                                                                                       
│   └── abc123_text_chunk_N                                                                                                                                                                                                       
├── Tables                                                                                                                                                                                                                        
│   ├── abc123_page_1_table_0 (ParentID: abc123, Type: table)                                                                                                                                                                     
│   │   └── Content: "| Header1 | Header2 |\n| --- | --- |\n| Val1 | Val2 |"                                                                                                                                                      
│   │   └── Metadata: {page_number: 1, row_count: 5, has_headers: true}                                                                                                                                                           
│   └── abc123_page_3_table_0                                                                                                                                                                                                     
└── Images (TODO)                                                                                                                                                                                                                 
└── abc123_page_2_image_0 (ParentID: abc123, Type: image)                                                                                                                                                                     
└── Content: "Caption from vision model"                                                                                                                                                                                  
└── ImageURL: "./uploads/abc123/images/img_0.png"
                                                                                                                                                                                                                                    
---                                                                                                                                                                                                                               
Dependencies

- Go: Fiber v2, go-elasticsearch v9, qdrant-go
- Python: pypdfium2, pypdf (BSD licensed - avoiding AGPL)
- Infrastructure: Qdrant, Elasticsearch 9.2.3, Ollama

  ---                                                                                                                                                                                                                               
Future Enhancements (TODOs)

1. Vision Model Integration: BLIP-2, GPT-4V, or LLaVA for image captioning
2. OCR: PaddleOCR for text extraction from images
3. Image Storage: S3/local filesystem with URL references
4. Type-Aware Retrieval: Filter by document type in queries
5. Cross-Modal Search: Text query → find relevant images

  ---                                                                                                                                                                                                                               
This summary provides complete context for continuing development on the GoRAG multimodal RAG system.