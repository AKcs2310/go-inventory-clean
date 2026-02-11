# Go Inventory API – Week 5 Assignment

## Assignment 5.1 – DB Integration & Clean Architecture

This project is a REST API built using:

- Go (Gin framework)
- PostgreSQL
- GORM
- Clean Architecture structure

### Features
- Layered architecture (domain, repository, usecase, delivery)
- PostgreSQL database integration
- Environment variable configuration
- Error handling (404 when record not found)
- REST endpoints for products

### Run the project

1. Setup PostgreSQL database
2. Add `.env` file:

DB_HOST=localhost  
DB_PORT=5432  
DB_USER=inventory_user  
DB_PASSWORD=StrongPass@123  
DB_NAME=inventory_db  

3. Run server:

go run cmd/server/main.go


Server runs on **http://localhost:8080**
STEP 5 — Stage and commit files
git add .
git commit -m "Week 5 Assignment 5.1 - Go Inventory Clean Architecture API"