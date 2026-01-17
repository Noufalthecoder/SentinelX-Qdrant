package services

import (
	"fmt"
	"math"
	"net/url"
	"securenetbackend/internal/models"
	"securenetbackend/internal/utils"
	"strings"
)

type DetectionEngine struct {
	vtService       *VirusTotalService
	supabaseService *SupabaseService
}

func NewDetectionEngine(vtService *VirusTotalService, supabase *SupabaseService) *DetectionEngine {
	return &DetectionEngine{
		vtService:       vtService,
		supabaseService: supabase,
	}
}

func (e *DetectionEngine) AnalyzeURL(targetURL string) models.ScanResult {
	score := 0
	details := []string{}
	category := "General"
	redirects := 0

	// 0. Parse URL & Admin Blocklist Check
	parsedURL, err := url.Parse(targetURL)
	if err == nil {
		domain := parsedURL.Hostname()
		blocked, _ := e.supabaseService.IsDomainBlocked(domain)
		if blocked {
			return models.ScanResult{
				URL:             targetURL,
				Type:            "url",
				RawScore:        999,
				NormalizedScore: 100,
				Score:           100,
				Verdict:         "Dangerous",
				Category:        "Admin Blocklist",
				Confidence:      "High",
				Details:         "Domain is manually blocked by admin",
				Action:          "BLOCK",
			}
		}

		// 0.2 Community Verified Check
		verifiedScam, _ := e.supabaseService.IsCommunityVerified(domain)
		if verifiedScam {
			return models.ScanResult{
				URL:             targetURL,
				Type:            "url",
				RawScore:        500,
				NormalizedScore: 100,
				Score:           100,
				Verdict:         "Dangerous",
				Category:        "Community Verified",
				Confidence:      "High",
				Details:         "Flagged as malicious by the Sentinel-X community",
				Action:          "BLOCK",
			}
		}

		// 0.5 Domain Age Check
		age, ageErr := e.vtService.GetDomainAge(domain)
		if ageErr == nil && age > 0 && age < 30 {
			score += 40
			details = append(details, fmt.Sprintf("Domain is very new (%d days old)", age))
		}
	}

	// 1. Redirect Analysis
	redirects, finalURL, redirectErr := utils.CheckRedirectChain(targetURL)
	if redirectErr == nil && redirects > 0 {
		if redirects > 2 {
			score += 25
			details = append(details, fmt.Sprintf("Multiple redirects detected (%d)", redirects))
		}
		if finalURL != targetURL {
			details = append(details, fmt.Sprintf("Redirects to: %s", finalURL))
		}
	}

	// 2. Specialized Scam Keywords
	scamKeywords := map[string]int{
		"phish": 30, "login": 25, "verify": 20, "account": 15,
		"google": 40, "upi": 45, "gov": 35, "gold": 45,
		"lottery": 50, "reward": 40, "win": 30, "claim": 30,
	}

	lowerURL := strings.ToLower(targetURL)
	for kw, weight := range scamKeywords {
		if strings.Contains(lowerURL, kw) {
			score += weight
			details = append(details, fmt.Sprintf("Flagged keyword: %s (+%d)", kw, weight))
		}
	}

	// Determine Category based on keywords
	if strings.Contains(lowerURL, "upi") {
		category = "UPI Scam"
	} else if strings.Contains(lowerURL, "google") {
		category = "Credential Phishing"
	} else if strings.Contains(lowerURL, "gov") {
		category = "Gov Impersonation"
	} else if strings.Contains(lowerURL, "gold") || strings.Contains(lowerURL, "lottery") {
		category = "Financial Fraud"
	}

	// 3. TLD Check
	if strings.Contains(targetURL, ".xyz") || strings.Contains(targetURL, ".top") || strings.Contains(targetURL, ".club") {
		score += 15
		details = append(details, "High-risk TLD detected")
	}

	// 4. VirusTotal Integration
	maliciousCount, vtErr := e.vtService.ScanURL(targetURL)
	if vtErr == nil && maliciousCount > 0 {
		vtScore := maliciousCount * 25
		score += vtScore
		details = append(details, fmt.Sprintf("VirusTotal flagged as malicious (%d engines)", maliciousCount))
	}

	// 5. Normalization & Verdict
	rawScore := score
	normalizedScore := int(math.Min(float64(rawScore), 100))

	verdict := "Safe"
	action := "NONE"
	confidence := "Low"

	if normalizedScore >= 80 {
		verdict = "Dangerous"
		action = "BLOCK"
		confidence = "High"
	} else if normalizedScore >= 40 {
		verdict = "Medium"
		action = "WARN"
		confidence = "Medium"
	} else if normalizedScore > 10 {
		confidence = "Medium"
	}

	return models.ScanResult{
		URL:             targetURL,
		Type:            "url",
		RawScore:        rawScore,
		NormalizedScore: normalizedScore,
		Score:           normalizedScore,
		Verdict:         verdict,
		Category:        category,
		Confidence:      confidence,
		RedirectCount:   redirects,
		Details:         strings.Join(details, "; "),
		Action:          action,
	}
}
