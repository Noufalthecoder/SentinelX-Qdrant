package models

import "time"

type ScanResult struct {
	ID              string    `json:"id,omitempty"`
	URL             string    `json:"url"`
	Type            string    `json:"type"` // url, sms, app
	RawScore        int       `json:"raw_score"`
	NormalizedScore int       `json:"normalized_score"` // 0-100
	Score           int       `json:"score"`            // Legacy compatibility
	Verdict         string    `json:"verdict"`          // Safe, Medium, Dangerous
	Category        string    `json:"category"`         // Google Auth, UPI, Lottery, etc.
	Confidence      string    `json:"confidence"`       // High, Medium, Low
	RedirectCount   int       `json:"redirects"`
	Details         string    `json:"details"`
	Action          string    `json:"action"` // "NONE", "WARN", "BLOCK"
	CreatedBy       string    `json:"created_by,omitempty"`
	CreatedAt       time.Time `json:"created_at,omitempty"`
}

type URLScanRequest struct {
	URL string `json:"url" binding:"required"`
}

type SMSScanRequest struct {
	Content string `json:"content" binding:"required"`
}

type CommunityReportRequest struct {
	URL      string `json:"url" binding:"required"`
	DeviceID string `json:"device_id"` // Track reporter identity anonymously
}
