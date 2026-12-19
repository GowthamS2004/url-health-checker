# URL Health Checker

A lightweight, containerized Go backend service that checks the health of multiple URLs concurrently and stores check history in PostgreSQL.

## Features
- **Concurrent URL Checking:** Uses goroutines, `sync.WaitGroup`, and `context` timeouts to check multiple URLs in parallel.
- **Persistent History:** Stores check results (`url`, `status`, `error`, `checked_at`) in PostgreSQL using `pgxpool`.
- **Auto-Migration on Startup:** Automatically creates the `check_results` table if it does not exist.
- **Input Validation:** Supports pagination/limiting on history queries via `?limit=` with proper HTTP `400` responses for invalid inputs.
- **Testable Architecture:** Uses interface-based storage so HTTP handlers are unit-tested independently.
- **Containerized Setup:** Multi-stage Alpine `Dockerfile` and `docker-compose.yml` for one-command deployment.

## Tech Stack
- **Language:** Go
- **Database:** PostgreSQL (`pgx/v5` / `pgxpool`)
- **Containerization:** Docker & Docker Compose

## Getting Started

### Prerequisites
- [Docker](https://docs.docker.com/get-docker/) and Docker Compose

### Run with Docker Compose
```bash
git clone [https://github.com/](https://github.com/)<your-username>/url-health-checker.git
cd url-health-checker
docker compose up --build -d