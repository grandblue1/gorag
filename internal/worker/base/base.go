package base

import (
	"time"

	"github.com/grandblue1/gorag/pkg/models"
)

// JobStatus represents the state of a processing job
type JobStatus string

const (
	JobStatusSubmitted  JobStatus = "submitted"
	JobStatusPending    JobStatus = "pending"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
)

// Job represents a document processing task
type Job struct {
	ID        string                 `json:"id"`
	Status    JobStatus              `json:"status"`
	Result    *models.ParsedDocument `json:"result,omitempty"`
	Error     string                 `json:"error,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// Worker defines the interface for async job processing
type Worker interface {
	// SubmitJob creates a new job and queues it for processing
	SubmitJob(jobID string) error

	// GetJob retrieves job status and result
	GetJob(jobID string) (*Job, bool)

	// ProcessWebhook handles incoming webhook with parsed document.
	// rawContent is the raw JSON payload (used by PostgresWorker to store in DB).
	ProcessWebhook(jobID string, status JobStatus, rawContent []byte, result *models.ParsedDocument, errorMsg string) error

	// Start begins the worker processing loop
	Start()

	// Stop gracefully shuts down the worker
	Stop()
}

// ConvertTableToMarkdown converts a table structure to markdown format
// This format is LLM-friendly and preserves table structure for better retrieval
func ConvertTableToMarkdown(table models.ExtractedTable) string {
	if len(table.Data) == 0 {
		return ""
	}

	var markdown string

	// Add headers if available
	if len(table.Headers) > 0 {
		// Header row
		markdown += "| " + JoinWithSeparator(table.Headers, " | ") + " |\n"

		// Separator row (markdown table syntax)
		separators := make([]string, len(table.Headers))
		for i := range separators {
			separators[i] = "---"
		}
		markdown += "| " + JoinWithSeparator(separators, " | ") + " |\n"
	}

	// Data rows
	for _, row := range table.Data {
		markdown += "| " + JoinWithSeparator(row, " | ") + " |\n"
	}

	return markdown
}

func JoinWithSeparator(items []string, separator string) string {
	result := ""
	for i, item := range items {
		if i > 0 {
			result += separator
		}
		result += item
	}
	return result
}
