package main

import (
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	config := LoadConfig()

	db, err := InitDB(config)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	router := gin.Default()

	// CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// API routes
	api := router.Group("/api")
	{
		// Portfolio routes
		api.GET("/portfolios", GetPortfolios(db))
		api.POST("/portfolios", CreatePortfolio(db))
		api.PUT("/portfolios/:id", UpdatePortfolio(db))
		api.DELETE("/portfolios/:id", DeletePortfolio(db))

		// Holdings routes
		api.GET("/portfolios/:id/holdings", GetHoldings(db))
		api.POST("/portfolios/:id/holdings", CreateHolding(db))
		api.DELETE("/holdings/:id", DeleteHolding(db))

		// Stock price route
		api.GET("/stocks/:symbol/price", GetStockPrice(config))
	}

	log.Printf("Server starting on port %s", config.Port)
	log.Fatal(router.Run(":" + config.Port))
}
