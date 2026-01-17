package services

import (
	"log"
	"securenetbackend/internal/models"

	"github.com/supabase-community/supabase-go"
)

type SupabaseService struct {
	client *supabase.Client
}

func NewSupabaseService(url, key string) *SupabaseService {
	if url == "" || key == "" {
		log.Println("Supabase credentials missing")
		return &SupabaseService{client: nil}
	}

	client, err := supabase.NewClient(url, key, nil)
	if err != nil {
		log.Printf("Failed to initialize Supabase client: %v", err)
		return &SupabaseService{client: nil}
	}

	return &SupabaseService{client: client}
}

func (s *SupabaseService) SaveScan(result models.ScanResult) error {
	if s.client == nil {
		return nil
	}

	_, _, err := s.client.From("scans").Insert(result, false, "", "", "").Execute()
	return err
}

func (s *SupabaseService) IsDomainBlocked(domain string) (bool, error) {
	if s.client == nil {
		return false, nil
	}

	var results []interface{}
	_, err := s.client.From("blocked_domains").Select("id", "exact", false).Eq("domain", domain).ExecuteTo(&results)
	if err != nil {
		return false, err
	}

	return len(results) > 0, nil
}

func (s *SupabaseService) SaveReport(url, domain, deviceID, verdict string, score int) error {
	if s.client == nil {
		return nil
	}

	report := map[string]interface{}{
		"url":                url,
		"domain":             domain,
		"reported_by_device": deviceID,
		"verdict":            verdict,
		"risk_score":         score,
		"status":             "pending",
	}

	_, _, err := s.client.From("community_reports").Insert(report, false, "", "", "").Execute()
	return err
}

func (s *SupabaseService) IsCommunityVerified(domain string) (bool, error) {
	if s.client == nil {
		return false, nil
	}

	var results []interface{}
	_, err := s.client.From("community_reports").
		Select("id", "exact", false).
		Eq("domain", domain).
		Eq("status", "verified").
		ExecuteTo(&results)

	return len(results) > 0, err
}
