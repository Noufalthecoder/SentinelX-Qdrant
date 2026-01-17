-- Migration Phase 2: Add Tracking & Blocking Fields
ALTER TABLE scans ADD COLUMN IF NOT EXISTS category TEXT;
ALTER TABLE scans ADD COLUMN IF NOT EXISTS action TEXT;

-- Indexing for faster admin queries
CREATE INDEX IF NOT EXISTS idx_scans_verdict ON scans(verdict);
CREATE INDEX IF NOT EXISTS idx_scans_created_at ON scans(created_at);
