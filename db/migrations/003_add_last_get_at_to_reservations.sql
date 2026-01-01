-- Migration: 003_add_last_get_at_to_reservations
-- Description: Add last_get_at tracking for stale reservation cleanup
-- Created: 2026-01-02

-- Add last_get_at column (nullable - NULL means never accessed)
ALTER TABLE reservations
ADD COLUMN last_get_at DATETIME;

-- Create composite index for efficient cleanup queries
-- Optimizes: WHERE status = 'waiting' AND last_get_at < ?
CREATE INDEX IF NOT EXISTS idx_reservations_status_last_get_at
ON reservations(status, last_get_at);
