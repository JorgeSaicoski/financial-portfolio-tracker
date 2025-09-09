# Backend API Deployment Guide

## Overview

This document covers the deployment of the Financial Portfolio Tracker backend API and PostgreSQL database. The frontend deployment will be covered separately once development is complete.

## Prerequisites

- Docker and Docker Compose installed
- Alpha Vantage API key (free from https://www.alphavantage.co/support/#api-key)
- Go 1.21+ (for local development)

## Environment Setup

1. **Create environment file**
   ```bash
   cp .env.example .env
   ```

2. **Configure environment variables**
   ```bash
   # Required: Add your Alpha Vantage API key
   ALPHA_VANTAGE_API_KEY=your_actual_api_key_here
   
   # Database credentials (can keep defaults for development)
   DB_HOST=postgres
   DB_PORT=5432
   DB_USER=portfolio_user
   DB_PASSWORD=portfolio_pass
   DB_NAME=portfolio_db
   
   # Backend configuration
   PORT=8080
   ```

## Backend + Database Deployment

### Option 1: Docker Compose (Recommended for Development)

```bash
# Start backend and database services using api profile
docker-compose --profile api up --build
```

### Option 2: Local Development

1. **Start PostgreSQL container**
   ```bash
   docker-compose up postgres
   ```

2. **Run backend locally**
   ```bash
   cd backend
   go mod tidy
   go run main.go
   ```

## API Verification

Once deployed, verify the backend is working:

```bash
# Health check
curl http://localhost:8080/health

# Get portfolios (should return sample data)
curl http://localhost:8080/api/portfolios

# Get stock price (requires valid API key)
curl http://localhost:8080/api/stocks/AAPL/price
```

## Database Schema

The PostgreSQL database includes:

- **Tables**: portfolios, holdings, stock_prices
- **Stored Procedures**: 
  - `calculate_portfolio_value(portfolio_id)`
  - `calculate_holding_performance(holding_id)`
  - `get_portfolio_summary(portfolio_id)`
- **Sample Data**: 3 portfolios with various holdings

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/api/portfolios` | Get all portfolios with calculated values |
| POST | `/api/portfolios` | Create new portfolio |
| PUT | `/api/portfolios/:id` | Update portfolio |
| DELETE | `/api/portfolios/:id` | Delete portfolio |
| GET | `/api/portfolios/:id/holdings` | Get portfolio holdings |
| POST | `/api/portfolios/:id/holdings` | Add holding to portfolio |
| DELETE | `/api/holdings/:id` | Remove holding |
| GET | `/api/stocks/:symbol/price` | Get current stock price from Alpha Vantage |

## Database Access

Connect to PostgreSQL for debugging:

```bash
# Using Docker
docker exec -it portfolio_postgres psql -U portfolio_user -d portfolio_db

# Using local psql
psql -h localhost -p 5432 -U portfolio_user -d portfolio_db
```

## Common Issues

1. **API Key Missing**: Ensure ALPHA_VANTAGE_API_KEY is set in .env
2. **Database Connection**: Check PostgreSQL container is running and healthy
3. **CORS Issues**: Backend includes CORS middleware for localhost:3000
4. **Rate Limiting**: Alpha Vantage free tier allows 5 calls/minute

## Logs and Debugging

```bash
# View backend logs
docker-compose logs backend

# View database logs
docker-compose logs postgres

# Follow logs in real-time
docker-compose logs -f backend
```

## Architecture Components

### Backend (Go + Gin)
- **Port**: 8080
- **Features**: REST API, raw SQL queries, Alpha Vantage integration
- **Dependencies**: Gin framework, PostgreSQL driver, CORS middleware

### Database (PostgreSQL)
- **Port**: 5432
- **Features**: Stored procedures, sample data, indexes for performance
- **Volume**: Persistent data storage

## Next Steps

1. **Frontend Development**: React TypeScript application with state management
2. **Integration Testing**: Connect frontend to backend API
3. **AWS Deployment**: ECS Fargate + RDS PostgreSQL setup

## Production Considerations

- Use environment variables for all sensitive configuration
- Implement proper logging and monitoring
- Set up database backups
- Configure SSL/TLS for production
- Use connection pooling for database
- Implement API rate limiting and authentication

---

**Status**: Backend API ready for frontend integration  
**Next Phase**: Frontend development and integration