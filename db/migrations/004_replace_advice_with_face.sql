-- Migration: 004_replace_advice_with_face
-- Description: Remove advice column and add face column for facial expression (0-5)
-- Created: 2026-01-02

BEGIN TRANSACTION;

ALTER TABLE reservations ADD COLUMN face INTEGER;
ALTER TABLE reservations DROP COLUMN advice;

COMMIT;
