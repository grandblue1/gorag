package base

import "encoding/json"

// PDFWebhookPayload represents the webhook payload from Python service
type PDFWebhookPayload struct {
	JobID   string          `json:"job_id"`
	Status  string          `json:"status"` // "completed" or "failed"
	Payload json.RawMessage `json:"payload,omitempty"`
	Error   string          `json:"error,omitempty"`
}
