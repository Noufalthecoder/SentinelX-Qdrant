package controllers

import (
	"log"
	"net/http"
	"net/url"
	"securenetbackend/internal/models"
	"securenetbackend/internal/services"

	"github.com/gin-gonic/gin"
)

type ScanController struct {
	detectionEngine *services.DetectionEngine
	supabaseService *services.SupabaseService
}

func NewScanController(engine *services.DetectionEngine, supabase *services.SupabaseService) *ScanController {
	return &ScanController{
		detectionEngine: engine,
		supabaseService: supabase,
	}
}

func (ctrl *ScanController) ScanURL(c *gin.Context) {
	var req models.URLScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := ctrl.detectionEngine.AnalyzeURL(req.URL)

	// Save to Supabase (asynchronously so it doesn't block the response)
	go func() {
		if err := ctrl.supabaseService.SaveScan(result); err != nil {
			log.Printf("Failed to save scan to Supabase: %v", err)
		}
	}()

	c.JSON(http.StatusOK, result)
}

func (ctrl *ScanController) ReportURL(c *gin.Context) {
	var req models.CommunityReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Scan it immediately to provide feedback
	result := ctrl.detectionEngine.AnalyzeURL(req.URL)

	// 2. Save to Community Reports table
	go func() {
		// Domain extraction for indexing
		var domain string
		if u, err := url.Parse(req.URL); err == nil {
			domain = u.Hostname()
		}

		if err := ctrl.supabaseService.SaveReport(req.URL, domain, req.DeviceID, result.Verdict, result.RawScore); err != nil {
			log.Printf("Failed to save report: %v", err)
		}
	}()

	c.JSON(http.StatusOK, gin.H{
		"message": "Report submitted. Our community thanks you!",
		"scan":    result,
	})
}
