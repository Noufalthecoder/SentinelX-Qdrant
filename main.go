package main

import (
	"log"
	"securenetbackend/internal/config"
	"securenetbackend/internal/controllers"
	"securenetbackend/internal/routes"
	"securenetbackend/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize services
	vtService := services.NewVirusTotalService(cfg.VirusTotalAPIKey)
	supabaseService := services.NewSupabaseService(cfg.SupabaseURL, cfg.SupabaseKey)
	detectionEngine := services.NewDetectionEngine(vtService, supabaseService)

	// Initialize controllers
	scanCtrl := controllers.NewScanController(detectionEngine, supabaseService)

	// Initialize Gin router
	r := gin.Default()

	// Setup routes
	routes.SetupRouter(r, scanCtrl)

	// Run the server
	log.Printf("Server starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
