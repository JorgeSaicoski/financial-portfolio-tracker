package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

const (
	AlphaVantageBaseURL = "https://www.alphavantage.co/query"
	RequestTimeout      = 10 * time.Second
)

func FetchStockPrice(symbol, apiKey string) (float64, error) {
	if apiKey == "" {
		return 0, fmt.Errorf("alpha vantage api key not configured")
	}

	url := fmt.Sprintf("%s?function=GLOBAL_QUOTE&symbol=%s&apikey=%s",
		AlphaVantageBaseURL, symbol, apiKey)

	client := &http.Client{
		Timeout: RequestTimeout,
	}

	resp, err := client.Get(url)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch stock price: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API request failed with status: %d", resp.StatusCode)
	}

	var alphaResp AlphaVantageResponse
	if err := json.NewDecoder(resp.Body).Decode(&alphaResp); err != nil {
		return 0, fmt.Errorf("failed to decode API response: %w", err)
	}

	// Check if we got valid data
	if alphaResp.GlobalQuote.Symbol == "" || alphaResp.GlobalQuote.Price == "" {
		return 0, fmt.Errorf("invalid symbol or API limit reached")
	}

	price, err := strconv.ParseFloat(alphaResp.GlobalQuote.Price, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse price: %w", err)
	}

	return price, nil
}
