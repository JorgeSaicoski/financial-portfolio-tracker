package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func InitDB(config *Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// Portfolio queries
func GetAllPortfolios(db *sql.DB) ([]Portfolio, error) {
	query := `
		SELECT id, name, description, created_at, 
		       COALESCE((SELECT calculate_portfolio_value(id)), 0) as total_value
		FROM portfolios 
		ORDER BY created_at DESC`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var portfolios []Portfolio
	for rows.Next() {
		var p Portfolio
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.CreatedAt, &p.TotalValue); err != nil {
			return nil, err
		}
		portfolios = append(portfolios, p)
	}

	return portfolios, rows.Err()
}

func InsertPortfolio(db *sql.DB, p *Portfolio) error {
	query := `INSERT INTO portfolios (name, description) VALUES ($1, $2) RETURNING id, created_at`
	return db.QueryRow(query, p.Name, p.Description).Scan(&p.ID, &p.CreatedAt)
}

func UpdatePortfolioByID(db *sql.DB, id int, p *Portfolio) error {
	query := `UPDATE portfolios SET name = $1, description = $2 WHERE id = $3`
	result, err := db.Exec(query, p.Name, p.Description, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("portfolio not found")
	}

	return nil
}

func DeletePortfolioByID(db *sql.DB, id int) error {
	// Delete holdings first due to foreign key constraint
	_, err := db.Exec(`DELETE FROM holdings WHERE portfolio_id = $1`, id)
	if err != nil {
		return err
	}

	query := `DELETE FROM portfolios WHERE id = $1`
	result, err := db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("portfolio not found")
	}

	return nil
}

// Holdings queries
func GetHoldingsByPortfolioID(db *sql.DB, portfolioID int) ([]Holding, error) {
	query := `
		SELECT h.id, h.portfolio_id, h.symbol, h.quantity, h.purchase_price, h.created_at,
		       COALESCE(sp.current_price, h.purchase_price) as current_price,
		       COALESCE(sp.updated_at, h.created_at) as price_updated_at
		FROM holdings h
		LEFT JOIN stock_prices sp ON h.symbol = sp.symbol
		WHERE h.portfolio_id = $1
		ORDER BY h.created_at DESC`

	rows, err := db.Query(query, portfolioID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var holdings []Holding
	for rows.Next() {
		var h Holding
		if err := rows.Scan(&h.ID, &h.PortfolioID, &h.Symbol, &h.Quantity,
			&h.PurchasePrice, &h.CreatedAt, &h.CurrentPrice, &h.PriceUpdatedAt); err != nil {
			return nil, err
		}
		holdings = append(holdings, h)
	}

	return holdings, rows.Err()
}

func InsertHolding(db *sql.DB, h *Holding) error {
	query := `INSERT INTO holdings (portfolio_id, symbol, quantity, purchase_price) 
	          VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	return db.QueryRow(query, h.PortfolioID, h.Symbol, h.Quantity, h.PurchasePrice).Scan(&h.ID, &h.CreatedAt)
}

func DeleteHoldingByID(db *sql.DB, id int) error {
	query := `DELETE FROM holdings WHERE id = $1`
	result, err := db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("holding not found")
	}

	return nil
}

// Stock price queries
func UpsertStockPrice(db *sql.DB, symbol string, price float64) error {
	query := `
		INSERT INTO stock_prices (symbol, current_price, updated_at) 
		VALUES ($1, $2, NOW()) 
		ON CONFLICT (symbol) 
		DO UPDATE SET current_price = $2, updated_at = NOW()`

	_, err := db.Exec(query, symbol, price)
	return err
}
