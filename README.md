# Go Backend Boilerplate

A production-ready Go backend boilerplate built with:

- Go
- Gin
- Huma
- Fx (Dependency Injection)
- GORM
- PostgreSQL
- Atlas Migrations
- Docker & Docker Compose
- Air (Hot Reload)
- Zap Logger

## Features

- Clean Architecture
- Dependency Injection using Fx
- Structured Logging with Zap
- PostgreSQL with GORM
- Atlas Database Migrations
- Dockerized Development Environment
- Hot Reload using Air
- OpenAPI Documentation via Huma
- Environment-based Configuration
- Modular Project Structure

## Project Structure

```text
cmd/
├── api/

database/
├── migrations/

handler/
repository/
service/
model/

packages/
└── pkg/
    └── framework/

route/
utils/
```

## Prerequisites

- Go 1.25+
- Docker
- Docker Compose
- Atlas CLI
- Air

## Installation

Clone the repository:

```bash
git clone <repository-url>
cd <repository-name>
```

Copy environment variables:

```bash
cp .env.example .env
```

Start services:

```bash
docker compose up --build
```

## Running Migrations

Generate migration:

```bash
make migrate-diff name=create_users_table
```

Apply migration:

```bash
make migrate-apply
```

Check migration status:

```bash
make migrate-status
```

## Development

Start with Air:

```bash
make dev
```

Build application:

```bash
make build
```

## API Documentation

Open:

```text
http://localhost:8080/docs
```

OpenAPI Spec:

```text
http://localhost:8080/openapi.yaml
```

## Environment Variables

See `.env.example`.

## License

MIT
