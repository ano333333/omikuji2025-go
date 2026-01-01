-- Migration: 001_create_reservations_table
-- Description: Create reservations table for UUID-based omikuji reservation system
-- Created: 2025-01-01

-- Create reservations table
CREATE TABLE IF NOT EXISTS reservations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uuid TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL,
    fortune TEXT,
    message TEXT,
    advice TEXT,
    error_message TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME
);

-- Create indexes for performance optimization

-- UUID lookup index (unique constraint)
CREATE UNIQUE INDEX IF NOT EXISTS idx_reservations_uuid
ON reservations(uuid);

-- Status filtering index (for queue management)
CREATE INDEX IF NOT EXISTS idx_reservations_status
ON reservations(status);

-- Cleanup query optimization index
CREATE INDEX IF NOT EXISTS idx_reservations_completed_at
ON reservations(completed_at);

-- Create trigger to automatically update updated_at timestamp
CREATE TRIGGER IF NOT EXISTS update_reservations_timestamp
AFTER UPDATE ON reservations
FOR EACH ROW
BEGIN
    UPDATE reservations
    SET updated_at = CURRENT_TIMESTAMP
    WHERE id = NEW.id;
END;
