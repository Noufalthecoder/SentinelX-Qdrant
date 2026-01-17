package services

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type VirusTotalService struct {
	APIKey string
}

func NewVirusTotalService(apiKey string) *VirusTotalService {
	return &VirusTotalService{APIKey: apiKey}
}

type VTReportResponse struct {
	Data struct {
		Attributes struct {
			LastAnalysisStats struct {
				Malicious  int `json:"malicious"`
				Suspicious int `json:"suspicious"`
				Undetected int `json:"undetected"`
				Harmless   int `json:"harmless"`
			} `json:"last_analysis_stats"`
		} `json:"attributes"`
	} `json:"data"`
}

func (s *VirusTotalService) ScanURL(targetURL string) (int, error) {
	if s.APIKey == "" {
		return 0, fmt.Errorf("VirusTotal API Key not configured")
	}

	urlID := base64.RawURLEncoding.EncodeToString([]byte(targetURL))
	apiURL := fmt.Sprintf("https://www.virustotal.com/api/v3/urls/%s", urlID)

	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("x-apikey", s.APIKey)
	req.Header.Set("accept", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return 0, nil
		}
		return 0, fmt.Errorf("VirusTotal API error: status %d", resp.StatusCode)
	}

	var result VTReportResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	return result.Data.Attributes.LastAnalysisStats.Malicious, nil
}

func (s *VirusTotalService) GetDomainAge(domain string) (int, error) {
	if s.APIKey == "" {
		return 0, fmt.Errorf("VirusTotal API Key not configured")
	}

	apiURL := fmt.Sprintf("https://www.virustotal.com/api/v3/domains/%s", domain)
	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("x-apikey", s.APIKey)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("VT API error: %d", resp.StatusCode)
	}

	var result struct {
		Data struct {
			Attributes struct {
				CreationDate int64 `json:"creation_date"`
			} `json:"attributes"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	if result.Data.Attributes.CreationDate == 0 {
		return 0, nil
	}

	creationTime := time.Unix(result.Data.Attributes.CreationDate, 0)
	daysOld := int(time.Since(creationTime).Hours() / 24)

	return daysOld, nil
}
