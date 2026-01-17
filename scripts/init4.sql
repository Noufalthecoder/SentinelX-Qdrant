-- Migration Phase 4: Community Reporting System
CREATE TABLE IF NOT EXISTS community_reports (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    url TEXT NOT NULL,
    domain TEXT NOT NULL,
    risk_score INTEGER,
    verdict TEXT,
    reported_by_device TEXT, -- Tracks the reporter without full Auth
    status TEXT DEFAULT 'pending', -- 'pending', 'verified', 'rejected'
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Add a comment for performance
CREATE INDEX IF NOT EXISTS idx_reports_domain ON community_reports(domain);
CREATE INDEX IF NOT EXISTS idx_reports_status ON community_reports(status);
