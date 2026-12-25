# Techshape API

Techshape API is a Go API for the Techshape news platform. It uses Fiber
for HTTP routing and PostgreSQL for article and authentication data.

## Features

- Publishes Indonesian and English article translations
- Lists published articles and retrieves article details by slug
- Provides health and admin authentication endpoints
- Uses JWT bearer authentication and bcrypt password hashes

## API endpoints

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/health` | API health check |
| `POST` | `/v1/auth/login` | Authenticate an admin or editor |
| `GET` | `/v1/admin/me` | Return the authenticated user's claims |
| `GET` | `/v1/articles?locale=id` | List Indonesian articles |
| `GET` | `/v1/articles?locale=en` | List English articles |
| `GET` | `/v1/articles/:slug?locale=id` | Get an article by locale and slug |

The default locale is Indonesian (`id`).

## Prerequisites

- Go (use the version declared in `go.mod`)
- Docker with Docker Compose
- `psql`, for applying migrations and seed data

## Run locally

From the repository root:

```sh
cd techshape-api

# Start PostgreSQL on host port 54323
docker compose up -d db
```

Configure the API environment for the local database:

```sh
export DATABASE_URL="postgresql://techshape:techshape@localhost:54323/techshape?sslmode=disable"
export JWT_SECRET="replace-with-a-secret-at-least-32-characters"
export PORT="8080"
```

Apply the database migrations and optional sample article:

```sh
psql "$DATABASE_URL" -f migrations/000001_create_articles.up.sql
psql "$DATABASE_URL" -f migrations/000002_create_users.up.sql
psql "$DATABASE_URL" -f seed.sql
```

To create an admin account, set credentials and run the seed command:

```sh
export ADMIN_EMAIL="admin@example.com"
export ADMIN_PASSWORD="a-password-with-at-least-12-characters"
go run ./cmd/seed-admin
```

Start the API:

```sh
go mod download
go run ./cmd/api
```

The API will listen on `http://localhost:8080` by default.

## Verify

```sh
curl http://localhost:8080/health
curl "http://localhost:8080/v1/articles?locale=id"
curl "http://localhost:8080/v1/articles?locale=en"
```

Login and access the protected admin endpoint:

```sh
TOKEN=$(curl -s -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"a-password-with-at-least-12-characters"}' |
  sed 's/.*"token":"\([^"]*\)".*/\1/')

curl http://localhost:8080/v1/admin/me \
  -H "Authorization: Bearer $TOKEN"
```

Stop the database:

```sh
docker compose down
```

To remove the persisted database volume:

```sh
docker compose down -v
```