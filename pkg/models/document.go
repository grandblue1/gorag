package models

type Document struct {
	ID        string                 `json:"id"`
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata"`
	Embedding []float32              `json:"embedding,omitempty"`
}

type SearchResult struct {
	Document Document `json:"document"`
	Score    float64  `json:"score"`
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
