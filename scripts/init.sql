-- 1. Table for storing scan results
CREATE TABLE IF NOT EXISTS scans (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    url TEXT NOT NULL,
    type TEXT NOT NULL, -- e.g., 'url'
    score INTEGER NOT NULL,
    verdict TEXT NOT NULL, -- 'Safe', 'Medium', 'Dangerous'
    category TEXT, -- 'UPI Scam', 'Financial Fraud', etc.
    details TEXT,
    action TEXT, -- 'BLOCK', 'WARN', 'NONE'
    created_at TIMESTAMPTZ DEFAULT now()
);

-- 2. Table for manually reported scams
CREATE TABLE IF NOT EXISTS reports (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    url TEXT NOT NULL,
    description TEXT,
    reported_by UUID, -- linked to auth.users
    status TEXT DEFAULT 'pending', -- 'pending', 'verified', 'ignored'
    created_at TIMESTAMPTZ DEFAULT now()
);

-- 3. Table for blocked domains (Global Blacklist)
CREATE TABLE IF NOT EXISTS blocked_domains (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    domain TEXT UNIQUE NOT NULL,
    reason TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Enable Row Level Security (RLS) - Optional for internal demo
-- ALTER TABLE scans ENABLE ROW LEVEL SECURITY;
-- CREATE POLICY "Enable access for all users" ON scans FOR ALL USING (true);
