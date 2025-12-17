-- Migration 004: Add Service Account Support
-- Adds type and service_api_key columns to cloudusers table

-- Add type column (VARCHAR instead of enum for simplicity)
ALTER TABLE cloudusers ADD COLUMN IF NOT EXISTS type VARCHAR(10) DEFAULT 'user' NOT NULL;

-- Add service_api_key column
ALTER TABLE cloudusers ADD COLUMN IF NOT EXISTS service_api_key VARCHAR(255);

-- Create index for API key lookups
CREATE INDEX IF NOT EXISTS idx_cloudusers_service_api_key ON cloudusers(service_api_key) WHERE service_api_key IS NOT NULL;

-- Update existing users to be type 'user'
UPDATE cloudusers SET type = 'user' WHERE type IS NULL OR type = '';

COMMENT ON COLUMN cloudusers.type IS 'Account type: user (JWT auth) or service (API key auth)';
COMMENT ON COLUMN cloudusers.service_api_key IS 'Unhashed API key for service accounts (NULL for regular users)';
