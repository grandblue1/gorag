-- Migration: Create processing_jobs table with LISTEN/NOTIFY support
-- Status lifecycle: submitted → pending → processing → completed/failed

CREATE TABLE IF NOT EXISTS processing_jobs (
    id         TEXT PRIMARY KEY,
    content    TEXT,  -- nullable: NULL when submitted, populated by webhook
    status     TEXT NOT NULL DEFAULT 'submitted',
    error_msg  TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Partial index for fast worker queries: only pending jobs matter
CREATE INDEX IF NOT EXISTS idx_processing_jobs_pending
    ON processing_jobs (status, created_at)
    WHERE status = 'pending';

-- Trigger function: notify workers when a job becomes pending
CREATE OR REPLACE FUNCTION notify_pending_job()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status = 'pending' THEN
        PERFORM pg_notify('new_pending_job', NEW.id);
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Fire on UPDATE only (SubmitJob inserts with status='submitted', webhook updates to 'pending')
DROP TRIGGER IF EXISTS trg_notify_pending_job ON processing_jobs;
CREATE TRIGGER trg_notify_pending_job
    AFTER UPDATE ON processing_jobs
    FOR EACH ROW
    EXECUTE FUNCTION notify_pending_job();
