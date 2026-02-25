package implementations

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	parserimpls "github.com/grandblue1/gorag/internal/parser/implementations"
	"github.com/grandblue1/gorag/internal/worker/base"
	"github.com/grandblue1/gorag/internal/worker/processor"
	"github.com/grandblue1/gorag/pkg/models"
)

// PostgresWorker implements Worker using PostgreSQL with LISTEN/NOTIFY
// for event-driven job processing.
//
// Architecture:
//   - N worker goroutines block on taskQueue channel (zero CPU when idle)
//   - 1 listenLoop goroutine maintains a dedicated LISTEN connection
//   - 1 pollLoop goroutine does a startup sweep + 30s fallback poll
//   - claimPendingJobs uses FOR UPDATE SKIP LOCKED to prevent duplicates
type PostgresWorker struct {
	pool         *pgxpool.Pool
	listenDSN    string
	processor    *processor.DocumentProcessor
	parser       *parserimpls.Parser
	workersCount int
	stopChan     chan struct{}
	wg           sync.WaitGroup
	taskQueue    chan ProcessTask
}

// NewPostgresWorker creates a new PostgresWorker.
func NewPostgresWorker(
	pool *pgxpool.Pool,
	listenDSN string,
	workersCount int,
	parser *parserimpls.Parser,
	proc *processor.DocumentProcessor,
) *PostgresWorker {
	return &PostgresWorker{
		pool:         pool,
		listenDSN:    listenDSN,
		processor:    proc,
		parser:       parser,
		workersCount: workersCount,
		stopChan:     make(chan struct{}),
		taskQueue:    make(chan ProcessTask, workersCount),
	}
}

// SubmitJob inserts a new job with status='submitted' and no content.
func (pw *PostgresWorker) SubmitJob(jobID string) error {
	_, err := pw.pool.Exec(context.Background(),
		`INSERT INTO processing_jobs (id, status) VALUES ($1, 'submitted')`,
		jobID,
	)
	if err != nil {
		return fmt.Errorf("SubmitJob: %w", err)
	}
	log.Printf("Job %s submitted", jobID)
	return nil
}

// GetJob retrieves job status from PostgreSQL.
func (pw *PostgresWorker) GetJob(jobID string) (*base.Job, bool) {
	var job base.Job
	var errorMsg *string

	err := pw.pool.QueryRow(context.Background(),
		`SELECT id, status, error_msg, created_at, updated_at FROM processing_jobs WHERE id = $1`,
		jobID,
	).Scan(&job.ID, &job.Status, &errorMsg, &job.CreatedAt, &job.UpdatedAt)

	if err != nil {
		return nil, false
	}

	if errorMsg != nil {
		job.Error = *errorMsg
	}

	return &job, true
}

// ProcessWebhook stores raw content and transitions job to 'pending',
// which triggers the NOTIFY via database trigger.
func (pw *PostgresWorker) ProcessWebhook(jobID string, status base.JobStatus, rawContent []byte, result *models.ParsedDocument, errorMsg string) error {
	if status == base.JobStatusFailed {
		_, err := pw.pool.Exec(context.Background(),
			`UPDATE processing_jobs SET status = 'failed', error_msg = $2, updated_at = NOW() WHERE id = $1`,
			jobID, errorMsg,
		)
		if err != nil {
			return fmt.Errorf("ProcessWebhook (failed): %w", err)
		}
		log.Printf("Job %s marked as failed: %s", jobID, errorMsg)
		return nil
	}

	// Store raw content and set status to 'pending' → triggers NOTIFY
	var contentStr *string
	if rawContent != nil {
		s := string(rawContent)
		contentStr = &s
	}

	_, err := pw.pool.Exec(context.Background(),
		`UPDATE processing_jobs SET content = $2, status = 'pending', updated_at = NOW() WHERE id = $1`,
		jobID, contentStr,
	)
	if err != nil {
		return fmt.Errorf("ProcessWebhook: %w", err)
	}

	log.Printf("Job %s set to pending (NOTIFY will fire)", jobID)
	return nil
}

// Start launches worker goroutines, the LISTEN loop, and the poll loop.
func (pw *PostgresWorker) Start() {
	// Start N worker goroutines
	for i := 0; i < pw.workersCount; i++ {
		pw.wg.Add(1)
		go pw.worker(i)
	}

	// Start LISTEN loop
	pw.wg.Add(1)
	go pw.listenLoop()

	// Start poll loop (includes startup sweep)
	pw.wg.Add(1)
	go pw.pollLoop()

	log.Printf("PostgresWorker started: %d workers, LISTEN + poll loop", pw.workersCount)
}

// Stop signals all goroutines to stop and waits for them to finish.
func (pw *PostgresWorker) Stop() {
	log.Println("Stopping PostgresWorker...")
	close(pw.stopChan)
	pw.wg.Wait()
	log.Println("PostgresWorker stopped")
}

// worker blocks on taskQueue and processes tasks.
func (pw *PostgresWorker) worker(id int) {
	defer pw.wg.Done()
	log.Printf("Worker %d started", id)

	for {
		select {
		case <-pw.stopChan:
			log.Printf("Worker %d stopped", id)
			return
		case task, ok := <-pw.taskQueue:
			if !ok {
				log.Printf("Worker %d: task queue closed", id)
				return
			}
			pw.processTask(id, task)
		}
	}
}

// processTask processes a single task and updates job status.
func (pw *PostgresWorker) processTask(workerID int, task ProcessTask) {
	log.Printf("Worker %d processing job %s", workerID, task.JobID)

	ctx := context.Background()
	err := pw.processor.ProcessDocument(ctx, task.JobID, task.Result)

	if err != nil {
		log.Printf("Worker %d: job %s failed: %v", workerID, task.JobID, err)
		pw.pool.Exec(ctx,
			`UPDATE processing_jobs SET status = 'failed', error_msg = $2, updated_at = NOW() WHERE id = $1`,
			task.JobID, err.Error(),
		)
		return
	}

	pw.pool.Exec(ctx,
		`UPDATE processing_jobs SET status = 'completed', updated_at = NOW() WHERE id = $1`,
		task.JobID,
	)
	log.Printf("Worker %d: job %s completed", workerID, task.JobID)
}

// listenLoop maintains a dedicated LISTEN connection with automatic reconnection.
func (pw *PostgresWorker) listenLoop() {
	defer pw.wg.Done()

	for {
		select {
		case <-pw.stopChan:
			log.Println("LISTEN loop stopped")
			return
		default:
		}

		if err := pw.runListener(); err != nil {
			log.Printf("LISTEN connection error: %v (reconnecting in 5s)", err)

			select {
			case <-pw.stopChan:
				return
			case <-time.After(5 * time.Second):
			}
		}
	}
}

// runListener establishes a dedicated pgx connection, runs LISTEN,
// and waits for notifications.
func (pw *PostgresWorker) runListener() error {
	ctx := context.Background()

	conn, err := pgx.Connect(ctx, pw.listenDSN)
	if err != nil {
		return fmt.Errorf("failed to connect for LISTEN: %w", err)
	}
	defer conn.Close(ctx)

	_, err = conn.Exec(ctx, "LISTEN new_pending_job")
	if err != nil {
		return fmt.Errorf("failed to LISTEN: %w", err)
	}

	log.Println("LISTEN connection established on 'new_pending_job'")

	for {
		select {
		case <-pw.stopChan:
			return nil
		default:
		}

		// WaitForNotification with a timeout so we can check stopChan periodically
		waitCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		notification, err := conn.WaitForNotification(waitCtx)
		cancel()

		if err != nil {
			// Timeout is normal, just loop to check stopChan
			if waitCtx.Err() != nil {
				continue
			}
			return fmt.Errorf("WaitForNotification: %w", err)
		}

		log.Printf("NOTIFY received: job %s", notification.Payload)
		pw.claimPendingJobs()
	}
}

// pollLoop runs a startup sweep immediately, then polls every 30s as a safety net.
func (pw *PostgresWorker) pollLoop() {
	defer pw.wg.Done()

	// Startup sweep: catch any jobs missed during downtime
	log.Println("Running startup sweep for pending jobs...")
	pw.claimPendingJobs()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-pw.stopChan:
			log.Println("Poll loop stopped")
			return
		case <-ticker.C:
			pw.claimPendingJobs()
		}
	}
}

// claimPendingJobs claims pending jobs using FOR UPDATE SKIP LOCKED
// to prevent duplicate processing across workers/instances.
func (pw *PostgresWorker) claimPendingJobs() {
	ctx := context.Background()

	tx, err := pw.pool.Begin(ctx)
	if err != nil {
		log.Printf("claimPendingJobs: failed to begin tx: %v", err)
		return
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx,
		`SELECT id, content FROM processing_jobs
		 WHERE status = 'pending'
		 ORDER BY created_at
		 LIMIT $1
		 FOR UPDATE SKIP LOCKED`,
		pw.workersCount,
	)
	if err != nil {
		log.Printf("claimPendingJobs: query error: %v", err)
		return
	}
	defer rows.Close()

	type claimedJob struct {
		id      string
		content *string
	}

	var claimed []claimedJob
	for rows.Next() {
		var job claimedJob
		if err := rows.Scan(&job.id, &job.content); err != nil {
			log.Printf("claimPendingJobs: scan error: %v", err)
			return
		}
		claimed = append(claimed, job)
	}

	if err := rows.Err(); err != nil {
		log.Printf("claimPendingJobs: rows error: %v", err)
		return
	}

	// Update claimed jobs to 'processing'
	for _, job := range claimed {
		_, err := tx.Exec(ctx,
			`UPDATE processing_jobs SET status = 'processing', updated_at = NOW() WHERE id = $1`,
			job.id,
		)
		if err != nil {
			log.Printf("claimPendingJobs: failed to update job %s: %v", job.id, err)
			return
		}
	}

	if err := tx.Commit(ctx); err != nil {
		log.Printf("claimPendingJobs: commit error: %v", err)
		return
	}

	// Parse and send to taskQueue OUTSIDE the transaction
	for _, job := range claimed {
		if job.content == nil {
			log.Printf("Job %s has no content, marking as failed", job.id)
			pw.pool.Exec(ctx,
				`UPDATE processing_jobs SET status = 'failed', error_msg = 'no content', updated_at = NOW() WHERE id = $1`,
				job.id,
			)
			continue
		}

		parsedDoc, err := pw.parser.Parse([]byte(*job.content))
		if err != nil {
			log.Printf("Job %s: parse error: %v", job.id, err)
			pw.pool.Exec(ctx,
				`UPDATE processing_jobs SET status = 'failed', error_msg = $2, updated_at = NOW() WHERE id = $1`,
				job.id, fmt.Sprintf("parse error: %v", err),
			)
			continue
		}

		select {
		case pw.taskQueue <- ProcessTask{JobID: job.id, Result: parsedDoc}:
			log.Printf("Job %s claimed and queued", job.id)
		case <-pw.stopChan:
			return
		}
	}
}
