package routes

import (
	"securenetbackend/internal/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine, scanCtrl *controllers.ScanController) {
	api := r.Group("/api")
	{
		scan := api.Group("/scan")
		{
			scan.POST("/url", scanCtrl.ScanURL)
		}

		api.POST("/report", scanCtrl.ReportURL)

		// Placeholder for other routes
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})
	}
}
