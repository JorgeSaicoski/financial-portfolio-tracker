package main

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Portfolio handlers
func GetPortfolios(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		portfolios, err := GetAllPortfolios(db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusOK, portfolios)
	}
}

func CreatePortfolio(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreatePortfolioRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}

		portfolio := Portfolio{
			Name:        req.Name,
			Description: req.Description,
		}

		if err := InsertPortfolio(db, &portfolio); err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusCreated, portfolio)
	}
}

func UpdatePortfolio(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid portfolio ID"})
			return
		}

		var req CreatePortfolioRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}

		portfolio := Portfolio{
			Name:        req.Name,
			Description: req.Description,
		}

		if err := UpdatePortfolioByID(db, id, &portfolio); err != nil {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Portfolio updated successfully"})
	}
}

func DeletePortfolio(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid portfolio ID"})
			return
		}

		if err := DeletePortfolioByID(db, id); err != nil {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Portfolio deleted successfully"})
	}
}

// Holdings handlers
func GetHoldings(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		portfolioID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid portfolio ID"})
			return
		}

		holdings, err := GetHoldingsByPortfolioID(db, portfolioID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusOK, holdings)
	}
}

func CreateHolding(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		portfolioID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid portfolio ID"})
			return
		}

		var req CreateHoldingRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}

		holding := Holding{
			PortfolioID:   portfolioID,
			Symbol:        req.Symbol,
			Quantity:      req.Quantity,
			PurchasePrice: req.PurchasePrice,
		}

		if err := InsertHolding(db, &holding); err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusCreated, holding)
	}
}

func DeleteHolding(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid holding ID"})
			return
		}

		if err := DeleteHoldingByID(db, id); err != nil {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Holding deleted successfully"})
	}
}

// Stock price handler
func GetStockPrice(config *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		symbol := c.Param("symbol")
		if symbol == "" {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Symbol is required"})
			return
		}

		price, err := FetchStockPrice(symbol, config.AlphaVantageAPIKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"symbol": symbol,
			"price":  price,
		})
	}
}
