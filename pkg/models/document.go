package models

type DocumentType string

const (
	DocumentTypeText  DocumentType = "text"
	DocumentTypeImage DocumentType = "image"
	DocumentTypeTable DocumentType = "table"
)

type Document struct {
	ID       string                 `json:"id"`
	ParentID string                 `json:"parent_id,omitempty"`
	Type     DocumentType           `json:"type"`
	Content  string                 `json:"content"`
	ImageURL string                 `json:"image_url,omitempty"`
	Metadata map[string]interface{} `json:"metadata"`
	// For both text and image descriptions
	Embedding []float32 `json:"embedding,omitempty"`
}

func (d *Document) IsText() bool {
	return d.Type == DocumentTypeText
}
func (d *Document) IsImage() bool {
	return d.Type == DocumentTypeImage
}
func (d *Document) IsTable() bool {
	return d.Type == DocumentTypeTable
}

func (d *Document) HasParent() bool {
	return d.ParentID != ""
}

type SearchResult struct {
	Document Document `json:"document"`
	Score    float64  `json:"score"`
}

type GroupedResults struct {
	ParentID string         // The page ID (e.g., "page_5")
	Results  []SearchResult // All chunks/images from this page
}
type RAGResponse struct {
	Answer    string         `json:"answer"`
	Sources   []SearchResult `json:"sources"`
	TokenUsed int            `json:"token_used"`
}

type TokenizerOutput struct {
	InputIDs      []uint32 `json:"input_ids"`
	TokenTypeIDs  []uint32 `json:"token_type_ids"`
	AttentionMask []uint32 `json:"attention_mask"`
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

type ExtractedImage struct {
	ImageID    string
	PageNumber int
	Data       []byte
	Format     string // "png", "jpeg", etc.
	Width      int
	Height     int
}

type ExtractedTable struct {
	TableID    string
	PageNumber int
	Data       [][]string  // 2D array: rows x columns
	Headers    []string    // Optional: first row as headers
	BBox       BoundingBox // Position on page
}

type BoundingBox struct {
	X0 float64 `json:"x0"` // Left
	Y0 float64 `json:"y0"` // Top
	X1 float64 `json:"x1"` // Right
	Y1 float64 `json:"y1"` // Bottom
}
