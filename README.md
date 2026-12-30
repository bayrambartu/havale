# Havale

## Requirements

- Go 1.27.5+
- Docker
- Docker Compose

## Environment Setup

Copy the example environment file:

```bash
cp .env.example .env
```

## Start PostgreSQL

Start the PostgreSQL container:

```bash
docker compose up -d
```

Check container status:

```bash
docker compose ps
```

PostgreSQL runs on `localhost:5434`.

## Run the Application

Load environment variables and start the application:

```bash
set -a
source .env
set +a

go run .
```

The server starts on:

```text
http://localhost:8080
```

## Health Check

```bash
curl http://localhost:8080/healthz
```

Expected response:

```json
{"status":"ok"}
```

## Run Tests

```bash
go test ./...
```

## Stop PostgreSQL

```bash
docker compose down
```
