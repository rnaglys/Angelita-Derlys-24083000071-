# Fullstack Project (React + Golang + PostgreSQL Docker)

This repository contains a full-stack web application skeleton built with:
- **Frontend**: React, TypeScript, Vite
- **Backend**: Golang (Clean Architecture) using Echo framework
- **Database**: PostgreSQL
- **Infrastructure**: Docker & Docker Compose

## Prerequisites
- Docker & Docker Compose
- (Optional) Go 1.21+ and Node.js 18+ if you want to run strictly locally outside of Docker.

## Getting Started

### 1. Setup Environment
Copy the `.env.example` to `.env`:
```bash
cp .env.example .env
```

### 2. Run Development Environment
The simplest way to run the application is via Docker Compose, which sets up the database, backend (with hot-reload using go run via Docker), and frontend (with Vite's dev server).

Using the provided Makefile:
```bash
make run
```
Or with docker-compose directly:
```bash
docker-compose up --build
```
- **Frontend** will be available at: http://localhost:5173
- **Backend API** will be available at: http://localhost:8080/api

### 3. Database Migrations
Migrations are automatically run when the backend container starts in development mode.
You can also run them manually using:
```bash
make migrate-up
make migrate-down
```

## Production / Staging Deployment
To test a production-ready build (using multi-stage Dockerfiles and Nginx for the frontend):
```bash
make run-staging
```
- The Staging Frontend will be built using Nginx and exposed on http://localhost:80
- The Staging Backend API will serve under http://localhost:8080

## Directory Structure
- `backend/`: Golang server using Clean Architecture.
  - `cmd/server/`: Entry point.
  - `internal/`: Domain, delivery, usecase, and repository logic.
  - `migrations/`: SQL files for DB schematic changes.
- `frontend/`: React Vite TypeScript application.
- `docker-compose.yml`: Local development setup with hot reloading.
- `docker-compose.staging.yml`: Production-like setup using Dockerfiles.
