-- Stored Procedures for Portfolio Calculations
-- Raw SQL stored procedures as required (no ORM)

-- Function to calculate total portfolio value
CREATE OR REPLACE FUNCTION calculate_portfolio_value(p_portfolio_id INTEGER)
RETURNS DECIMAL(15,2) AS $$
DECLARE
    total_value DECIMAL(15,2) := 0;
    holding_record RECORD;
BEGIN
    -- Calculate total value using current prices or purchase prices as fallback
    FOR holding_record IN
        SELECT 
            h.quantity,
            COALESCE(sp.current_price, h.purchase_price) as effective_price
        FROM holdings h
        LEFT JOIN stock_prices sp ON h.symbol = sp.symbol
        WHERE h.portfolio_id = p_portfolio_id
    LOOP
        total_value := total_value + (holding_record.quantity * holding_record.effective_price);
    END LOOP;
    
    RETURN total_value;
END;
$$ LANGUAGE plpgsql;

-- Function to calculate holding value with profit/loss
CREATE OR REPLACE FUNCTION calculate_holding_performance(p_holding_id INTEGER)
RETURNS TABLE(
    holding_id INTEGER,
    symbol VARCHAR(10),
    quantity INTEGER,
    purchase_price DECIMAL(10,2),
    current_price DECIMAL(10,2),
    total_cost DECIMAL(15,2),
    current_value DECIMAL(15,2),
    profit_loss DECIMAL(15,2),
    profit_loss_percentage DECIMAL(5,2)
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        h.id,
        h.symbol,
        h.quantity,
        h.purchase_price,
        COALESCE(sp.current_price, h.purchase_price) as current_price,
        (h.quantity * h.purchase_price) as total_cost,
        (h.quantity * COALESCE(sp.current_price, h.purchase_price)) as current_value,
        (h.quantity * COALESCE(sp.current_price, h.purchase_price)) - (h.quantity * h.purchase_price) as profit_loss,
        CASE 
            WHEN h.purchase_price > 0 THEN
                ROUND(((COALESCE(sp.current_price, h.purchase_price) - h.purchase_price) / h.purchase_price * 100)::DECIMAL, 2)
            ELSE 0
        END as profit_loss_percentage
    FROM holdings h
    LEFT JOIN stock_prices sp ON h.symbol = sp.symbol
    WHERE h.id = p_holding_id;
END;
$$ LANGUAGE plpgsql;

-- Function to get portfolio summary with performance metrics
CREATE OR REPLACE FUNCTION get_portfolio_summary(p_portfolio_id INTEGER)
RETURNS TABLE(
    portfolio_name VARCHAR(255),
    total_holdings INTEGER,
    total_invested DECIMAL(15,2),
    current_value DECIMAL(15,2),
    total_profit_loss DECIMAL(15,2),
    performance_percentage DECIMAL(5,2)
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        p.name,
        COUNT(h.id)::INTEGER as total_holdings,
        COALESCE(SUM(h.quantity * h.purchase_price), 0) as total_invested,
        COALESCE(calculate_portfolio_value(p.id), 0) as current_value,
        COALESCE(calculate_portfolio_value(p.id), 0) - COALESCE(SUM(h.quantity * h.purchase_price), 0) as total_profit_loss,
        CASE 
            WHEN COALESCE(SUM(h.quantity * h.purchase_price), 0) > 0 THEN
                ROUND(((COALESCE(calculate_portfolio_value(p.id), 0) - COALESCE(SUM(h.quantity * h.purchase_price), 0)) / COALESCE(SUM(h.quantity * h.purchase_price), 1) * 100)::DECIMAL, 2)
            ELSE 0
        END as performance_percentage
    FROM portfolios p
    LEFT JOIN holdings h ON p.id = h.portfolio_id
    WHERE p.id = p_portfolio_id
    GROUP BY p.id, p.name;
END;
$$ LANGUAGE plpgsql;