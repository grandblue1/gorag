package base

import (
	"time"

	"github.com/grandblue1/gorag/pkg/models"
)

// JobStatus represents the state of a processing job
type JobStatus string

const (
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

	// ProcessWebhook handles incoming webhook with parsed document
	ProcessWebhook(jobID string, status JobStatus, result *models.ParsedDocument, errorMsg string) error

	// Start begins the worker processing loop
	Start()

	// Stop gracefully shuts down the worker
	Stop()
}
