# Financial Portfolio Tracker

A 3-tier web application for managing investment portfolios built for technical interview demonstration.

## Architecture

- **Presentation Tier**: React with TypeScript and Context API
- **Business Logic Tier**: Go with Gin framework using raw SQL
- **Data Tier**: PostgreSQL with stored procedures

## Features

- Create and manage investment portfolios
- Add/remove stock holdings
- Real-time stock price integration via Alpha Vantage API
- Portfolio value calculations using stored procedures
- Full CRUD operations with state management

## Tech Stack

### Frontend
- React 18 with TypeScript
- Context API for state management
- Tailwind CSS for styling
- Fetch API for HTTP requests

### Backend
- Go 1.21+ with Gin framework
- PostgreSQL driver (pq)
- Raw SQL queries only (no ORM)
- Alpha Vantage API integration

### Database
- PostgreSQL 15
- Raw SQL with stored procedures
- Docker containerized

## Prerequisites

- Docker and Docker Compose
- Go 1.21+
- Node.js 18+
- Alpha Vantage API key (free at https://www.alphavantage.co/support/#api-key)

## Quick Start

1. **Clone and setup environment**
   ```bash
   git clone github.com/JorgeSaicoski/financial-portfolio-tracker
   cd financial-portfolio-tracker
   cp .env.example .env
   ```

2. **Add Alpha Vantage API key to .env**
   ```
   ALPHA_VANTAGE_API_KEY=your_api_key_here
   ```

3. **Start with Docker Compose**
   ```bash
   docker-compose up --build
   ```

4. **Access the application**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - Database: localhost:5432

## Development Setup

### Backend Development
```bash
cd backend
go mod tidy
go run main.go
```

### Frontend Development
```bash
cd frontend
npm install
npm start
```

### Database Only
```bash
docker-compose up postgres
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/portfolios` | Get all portfolios |
| POST | `/api/portfolios` | Create new portfolio |
| PUT | `/api/portfolios/:id` | Update portfolio |
| DELETE | `/api/portfolios/:id` | Delete portfolio |
| GET | `/api/portfolios/:id/holdings` | Get portfolio holdings |
| POST | `/api/portfolios/:id/holdings` | Add holding to portfolio |
| DELETE | `/api/holdings/:id` | Remove holding |
| GET | `/api/stocks/:symbol/price` | Get current stock price |

## Database Schema

### Tables
- `portfolios`: Portfolio information
- `holdings`: Stock holdings per portfolio
- `stock_prices`: Cached stock price data

### Stored Procedures
- `calculate_portfolio_value()`: Calculate total portfolio value
- `update_holding_value()`: Update individual holding values

## AWS Deployment

### Prerequisites
- AWS CLI configured
- ECS cluster created
- RDS PostgreSQL instance

### Deploy Steps
```bash
cd aws
chmod +x deploy.sh
./deploy.sh
```

### AWS Architecture
- **ECS Fargate**: Container hosting
- **Application Load Balancer**: Traffic distribution
- **RDS PostgreSQL**: Database
- **VPC**: Network isolation

## Testing

Run setup script for sample data:
```bash
chmod +x scripts/setup.sh
./scripts/setup.sh
```

## Environment Variables

```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=portfolio_user
DB_PASSWORD=portfolio_pass
DB_NAME=portfolio_db

# External API
ALPHA_VANTAGE_API_KEY=your_api_key

# Server
PORT=8080
```

## Project Structure

```
├── backend/           # Go backend application
├── frontend/          # React TypeScript frontend
├── database/          # PostgreSQL initialization scripts
├── aws/              # AWS deployment configurations
└── scripts/          # Development and deployment scripts
```

## Technical Requirements Fulfilled

✅ **N-Tier Architecture**: 3-tier separation (Presentation, Logic, Data)  
✅ **CRUD Operations**: Full portfolio and holdings management  
✅ **State Management**: React Context API implementation  
✅ **External API**: Alpha Vantage stock price integration  
✅ **PostgreSQL**: Raw SQL queries with stored procedures  
✅ **AWS Deployment**: ECS Fargate with RDS PostgreSQL  

## Development Timeline

- **Day 1**: Backend development with database setup
- **Day 2**: Frontend development with API integration  
- **Day 3**: AWS deployment and documentation

## Troubleshooting

### Common Issues

1. **API Rate Limiting**: Free Alpha Vantage has 5 calls/minute limit
2. **CORS Issues**: Ensure backend CORS middleware is configured
3. **Database Connection**: Check PostgreSQL container is running

### Useful Commands

```bash
# View logs
docker-compose logs backend
docker-compose logs frontend
docker-compose logs postgres

# Restart services
docker-compose restart backend
docker-compose restart frontend

# Clean rebuild
docker-compose down
docker-compose up --build
```

## License

MIT License - Built for technical interview demonstration.