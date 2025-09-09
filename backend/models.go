package main

import (
	"time"
)

type Portfolio struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	TotalValue  float64   `json:"total_value"`
}

type Holding struct {
	ID             int       `json:"id"`
	PortfolioID    int       `json:"portfolio_id"`
	Symbol         string    `json:"symbol"`
	Quantity       int       `json:"quantity"`
	PurchasePrice  float64   `json:"purchase_price"`
	CurrentPrice   float64   `json:"current_price"`
	CreatedAt      time.Time `json:"created_at"`
	PriceUpdatedAt time.Time `json:"price_updated_at"`
}

type StockPrice struct {
	Symbol       string    `json:"symbol"`
	CurrentPrice float64   `json:"current_price"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AlphaVantageResponse struct {
	GlobalQuote struct {
		Symbol string `json:"01. symbol"`
		Price  string `json:"05. price"`
	} `json:"Global Quote"`
}

type CreatePortfolioRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type CreateHoldingRequest struct {
	Symbol        string  `json:"symbol" binding:"required"`
	Quantity      int     `json:"quantity" binding:"required,min=1"`
	PurchasePrice float64 `json:"purchase_price" binding:"required,min=0"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
