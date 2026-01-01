-- Migration: 002_add_user_input_to_reservations
-- Description: Add user_input column for personalized fortune generation
-- Created: 2026-01-02

-- Add user_input column (NOT NULL with default for existing rows)
ALTER TABLE reservations
ADD COLUMN user_input TEXT NOT NULL DEFAULT '';

-- Note: SQLite doesn't support adding NOT NULL columns without a default
-- For existing rows, empty string is used as default
-- New inserts will require user_input to be provided explicitly
