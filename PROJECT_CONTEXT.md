# Project Context & AI Rules

This file provides context for AI assistants to collaborate effectively on the `first-golang-app` project.

## Project Overview
A Go-based web application following Clean Architecture principles, using Gin for the web layer and GORM for database interactions.

## Tech Stack
- **Language:** Go (Golang)
- **Web Framework:** [Gin Gonic](https://github.com/gin-gonic/gin)
- **ORM:** [GORM](https://gorm.io/)
- **Live Reload:** [Air](https://github.com/cosmtrek/air)
- **Database:** MySQL/PostgreSQL (configurable via `.env`)

## Project Structure
- `cmd/`: Application entry points (e.g., `main.go`).
- `config/`: Configuration management and environment variable loading.
- `internal/`: Private application code.
    - `models/`: GORM models and database schema definitions.
    - `repositories/`: Data access layer (GORM logic).
    - `services/`: Business logic layer.
    - `controllers/`: HTTP handlers/routes logic.

## Coding Standards & Patterns
- **Architecture:** Always follow the **Repository Pattern** and **Dependency Injection**.
- **GORM Usage:** 
    - Use `gorm` tags for database constraints.
    - Prefer `db.First`, `db.Find`, `db.Create`, `db.Save`, `db.Delete`.
    - Use `gorm.DeletedAt` for soft deletes in models.
- **Naming:** 
    - Use CamelCase for Go types and exported functions.
    - Use snake_case for JSON tags.
- **Error Handling:** Check errors immediately and return them up the stack.

## AI Interaction Rules
1. **Language:** Always provide explanations and comments in **Vietnamese**.
2. **Context:** If a request involves database changes, suggest updates to the corresponding `models` and `repositories`.
3. **Drafting:** When creating new components, follow the interface-based approach (e.g., define an interface in `repositories` and implement it).
4. **Consistency:** Ensure the `go.mod` package name is respected (note: currently using `example/web-service-gin` but workspace is `first-golang-app`).
