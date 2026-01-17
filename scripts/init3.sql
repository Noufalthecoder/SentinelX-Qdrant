-- Migration Phase 3: Advanced Reporting & Admin Control
ALTER TABLE scans ADD COLUMN IF NOT EXISTS raw_score INTEGER;
ALTER TABLE scans ADD COLUMN IF NOT EXISTS normalized_score INTEGER;
ALTER TABLE scans ADD COLUMN IF NOT EXISTS confidence TEXT;
ALTER TABLE scans ADD COLUMN IF NOT EXISTS redirects INTEGER;

-- Create Admin Blocklist Table
CREATE TABLE IF NOT EXISTS blocked_domains (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    domain TEXT UNIQUE NOT NULL,
    reason TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Example Admin Block (for manual testing)
-- INSERT INTO blocked_domains (domain, reason) VALUES ('malicious-example.com', 'Reported via community');
