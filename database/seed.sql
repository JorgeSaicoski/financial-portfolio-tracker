-- Sample data for testing and demonstration
-- Portfolio Tracker seed data

-- Insert sample portfolios
INSERT INTO portfolios (name, description) VALUES 
('Tech Growth Portfolio', 'Focus on technology companies with high growth potential'),
('Dividend Income Portfolio', 'Conservative portfolio focused on dividend-paying stocks'),
('S&P 500 Core Holdings', 'Diversified portfolio tracking major S&P 500 companies');

-- Insert sample holdings for Tech Growth Portfolio (ID: 1)
INSERT INTO holdings (portfolio_id, symbol, quantity, purchase_price) VALUES 
(1, 'AAPL', 50, 150.25),
(1, 'GOOGL', 25, 2650.75),
(1, 'MSFT', 75, 310.50),
(1, 'NVDA', 30, 450.00),
(1, 'TSLA', 20, 850.25);

-- Insert sample holdings for Dividend Income Portfolio (ID: 2)
INSERT INTO holdings (portfolio_id, symbol, quantity, purchase_price) VALUES 
(2, 'JNJ', 100, 165.30),
(2, 'PG', 80, 142.75),
(2, 'KO', 150, 58.90),
(2, 'PFE', 200, 45.20),
(2, 'VZ', 120, 52.15);

-- Insert sample holdings for S&P 500 Core Holdings (ID: 3)
INSERT INTO holdings (portfolio_id, symbol, quantity, purchase_price) VALUES 
(3, 'SPY', 100, 420.75),
(3, 'QQQ', 50, 350.25),
(3, 'IWM', 75, 195.50),
(3, 'XLF', 200, 35.80),
(3, 'XLE', 150, 68.90);

-- Insert sample stock prices (simulating cached API data)
INSERT INTO stock_prices (symbol, current_price, updated_at) VALUES 
('AAPL', 175.50, CURRENT_TIMESTAMP - INTERVAL '5 minutes'),
('GOOGL', 2750.25, CURRENT_TIMESTAMP - INTERVAL '3 minutes'),
('MSFT', 340.75, CURRENT_TIMESTAMP - INTERVAL '7 minutes'),
('NVDA', 520.00, CURRENT_TIMESTAMP - INTERVAL '2 minutes'),
('TSLA', 780.50, CURRENT_TIMESTAMP - INTERVAL '4 minutes'),
('JNJ', 168.75, CURRENT_TIMESTAMP - INTERVAL '10 minutes'),
('PG', 148.25, CURRENT_TIMESTAMP - INTERVAL '8 minutes'),
('KO', 62.10, CURRENT_TIMESTAMP - INTERVAL '6 minutes'),
('PFE', 48.90, CURRENT_TIMESTAMP - INTERVAL '9 minutes'),
('VZ', 54.30, CURRENT_TIMESTAMP - INTERVAL '12 minutes'),
('SPY', 435.20, CURRENT_TIMESTAMP - INTERVAL '1 minute'),
('QQQ', 365.75, CURRENT_TIMESTAMP - INTERVAL '15 minutes'),
('IWM', 205.25, CURRENT_TIMESTAMP - INTERVAL '11 minutes'),
('XLF', 38.50, CURRENT_TIMESTAMP - INTERVAL '13 minutes'),
('XLE', 72.75, CURRENT_TIMESTAMP - INTERVAL '14 minutes');