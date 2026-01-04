-- Migration: 005_add_client_ip_to_reservations
-- Description: Add client_ip column for IP-based rate limiting
-- Created: 2026-01-04

BEGIN TRANSACTION;

ALTER TABLE reservations ADD COLUMN client_ip TEXT;

CREATE INDEX IF NOT EXISTS idx_reservations_client_ip_status
ON reservations(client_ip, status);

COMMIT;
