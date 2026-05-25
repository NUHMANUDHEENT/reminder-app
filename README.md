# Reminder System

A Go-based REST API for managing tasks and reminder rules with a background scheduler.

## Tech Stack
- **Go** with Gin framework
- **GORM** as ORM
- **PostgreSQL** as database
- **robfig/cron v3** for background scheduler
- **godotenv** for environment configuration

## Project Structure
```
reminder-system/
├── cmd/
│   └── main.go                 # Entry point
├── internal/
│   ├── models/                 # Database models
│   ├── handlers/               # HTTP handlers
│   ├── repository/             # Database operations
│   ├── services/               # Business logic
│   ├── scheduler/              # Cron jobs
│   ├── database/               # DB connection & seed
│   └── routes/                 # API routing
├── .env                        # Configuration
├── go.mod                      # Dependencies
└── README.md                   # Documentation
```

## Setup Instructions

### 1. Prerequisites
- Go 1.20+ installed
- PostgreSQL database running

### 2. Configure Environment
Create a `.env` file in the root directory (one is provided by default):
```env
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=reminder_db
DB_PORT=5432
PORT=8080
```

### 3. Install Dependencies
```bash
go mod tidy
```

### 4. Run the Application
```bash
go run cmd/main.go
```
The application will automatically migrate the database schema and seed initial task data on startup.

## API Documentation

### Reminder Rules
- `POST   /api/rules`         - Create a new rule
- `GET    /api/rules`         - List all rules
- `GET    /api/rules/:id`     - Get a specific rule
- `PUT    /api/rules/:id`     - Update a rule
- `DELETE /api/rules/:id`     - Delete a rule
- `PATCH  /api/rules/:id/toggle` - Activate/Deactivate a rule

### Audit Logs
- `GET /api/audit-logs`       - List all logs
- `GET /api/audit-logs/:id`   - Get a specific log

## Background Scheduler
The system includes a scheduler that runs every 1 minute. It checks for active reminder rules and pending tasks, logging matches and creating audit logs. 
Note: The matching logic (`evaluateRule`) is currently a placeholder for future implementation.
