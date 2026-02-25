package implementations

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/grandblue1/gorag/internal/worker/base"
	"github.com/grandblue1/gorag/internal/worker/processor"
	"github.com/grandblue1/gorag/pkg/models"
)

// ProcessTask represents a job to be processed by workers
type ProcessTask struct {
	JobID  string
	Result *models.ParsedDocument
}

// InMemoryWorker implements Worker interface with in-memory job storage
type InMemoryWorker struct {
	jobs        map[string]*base.Job
	jobsMux     sync.RWMutex
	taskQueue   chan ProcessTask
	workerCount int
	stopChan    chan struct{}
	wg          sync.WaitGroup
	processor   *processor.DocumentProcessor
}

// NewInMemoryWorker creates a new in-memory worker
func NewInMemoryWorker(
	workerCount int,
	proc *processor.DocumentProcessor,
) *InMemoryWorker {
	return &InMemoryWorker{
		jobs:        make(map[string]*base.Job),
		taskQueue:   make(chan ProcessTask, 100),
		workerCount: workerCount,
		stopChan:    make(chan struct{}),
		processor:   proc,
	}
}

// Start begins the worker processing loop
func (w *InMemoryWorker) Start() {
	log.Printf("Starting %d workers", w.workerCount)

	for workerId := 0; workerId < w.workerCount; workerId++ {
		w.wg.Add(1)
		go w.worker(workerId)
	}
}

// Stop gracefully shuts down the worker
func (w *InMemoryWorker) Stop() {
	log.Println("Stopping workers...")

	close(w.stopChan)
	w.wg.Wait()
	close(w.taskQueue)

	log.Println("All workers stopped gracefully")
}

// SubmitJob creates a new job in pending state
func (w *InMemoryWorker) SubmitJob(jobID string) error {
	w.jobsMux.Lock()
	defer w.jobsMux.Unlock()

	if _, exists := w.jobs[jobID]; exists {
		return fmt.Errorf("job %s already exists", jobID)
	}

	job := &base.Job{
		ID:        jobID,
		Status:    base.JobStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	w.jobs[jobID] = job
	log.Printf("Job %s submitted", jobID)

	return nil
}

// GetJob retrieves job status and result
func (w *InMemoryWorker) GetJob(jobID string) (*base.Job, bool) {
	w.jobsMux.RLock()
	defer w.jobsMux.RUnlock()

	job, exists := w.jobs[jobID]
	return job, exists
}

// ProcessWebhook handles incoming webhook with parsed document.
// rawContent is ignored by InMemoryWorker (used by PostgresWorker).
func (w *InMemoryWorker) ProcessWebhook(jobID string, status base.JobStatus, rawContent []byte, result *models.ParsedDocument, errorMsg string) error {
	w.jobsMux.Lock()
	job, exists := w.jobs[jobID]
	if !exists {
		w.jobsMux.Unlock()
		return fmt.Errorf("job %s not found", jobID)
	}

	job.Status = base.JobStatusProcessing
	job.UpdatedAt = time.Now()
	w.jobsMux.Unlock()

	if status == base.JobStatusFailed {
		w.jobsMux.Lock()
		job.Status = base.JobStatusFailed
		job.Error = errorMsg
		job.UpdatedAt = time.Now()
		w.jobsMux.Unlock()

		log.Printf("Job %s failed: %s", jobID, errorMsg)
		return nil
	}

	select {
	case w.taskQueue <- ProcessTask{JobID: jobID, Result: result}:
		log.Printf("Job %s queued for processing", jobID)
		return nil
	default:
		w.jobsMux.Lock()
		job.Status = base.JobStatusFailed
		job.Error = "task queue is full"
		job.UpdatedAt = time.Now()
		w.jobsMux.Unlock()

		return fmt.Errorf("task queue is full")
	}
}

// worker processes tasks from the queue
func (w *InMemoryWorker) worker(workerID int) {
	defer w.wg.Done()

	log.Printf("Worker %d started", workerID)

	for {
		select {
		case <-w.stopChan:
			log.Printf("Worker %d stopped", workerID)
			return

		case task, ok := <-w.taskQueue:
			if !ok {
				log.Printf("Worker %d: task queue closed", workerID)
				return
			}

			w.processTask(workerID, task)
		}
	}
}

// processTask delegates to the shared DocumentProcessor
func (w *InMemoryWorker) processTask(workerID int, task ProcessTask) {
	log.Printf("Worker %d processing job %s", workerID, task.JobID)

	w.jobsMux.RLock()
	job, exists := w.jobs[task.JobID]
	w.jobsMux.RUnlock()

	if !exists {
		log.Printf("Worker %d: job %s not found", workerID, task.JobID)
		return
	}

	ctx := context.Background()

	if err := w.processor.ProcessDocument(ctx, task.JobID, task.Result); err != nil {
		w.jobsMux.Lock()
		job.Status = base.JobStatusFailed
		job.Error = err.Error()
		job.UpdatedAt = time.Now()
		w.jobsMux.Unlock()

		log.Printf("Worker %d: job %s failed: %v", workerID, task.JobID, err)
		return
	}

	w.jobsMux.Lock()
	job.Result = task.Result
	job.Status = base.JobStatusCompleted
	job.UpdatedAt = time.Now()
	w.jobsMux.Unlock()
}
