# Staxa Demo: Go (Chi) + PostgreSQL — Contact Manager

A fullstack contact manager application built with **Go**, the **Chi router**, and **PostgreSQL**. This is a demo/starter template designed for deployment on the [Staxa PaaS platform](https://staxa.dev).

## Tech Stack

- **Runtime**: Go 1.22
- **Router**: Chi v5
- **Database**: PostgreSQL 16 (via pgx/pgxpool)
- **Templates**: Go html/template (embedded)
- **Port**: 8080

## Features

- Full CRUD for contacts (name, email, phone, notes)
- Server-rendered HTML UI with clean, responsive design
- JSON REST API at `/api/contacts`
- Health check endpoint at `/healthz` with DB connectivity verification
- Automatic schema migration and seed data on first startup

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | — | PostgreSQL connection string |
| `PORT` | No | `8080` | HTTP server port |

## Local Development

```bash
# Ensure PostgreSQL is running and create a database
createdb go_chi_postgres

# Set the database URL and run
export DATABASE_URL="postgresql://postgres:postgres@localhost:5432/go_chi_postgres?sslmode=disable"
go run .
```

The app will be available at http://localhost:8080.

## Running with Docker

```bash
# Build the image
docker build -t staxa-demo-go-chi-postgres .

# Run with a PostgreSQL instance
docker run \
  -e DATABASE_URL="postgresql://postgres:postgres@host.docker.internal:5432/go_chi_postgres" \
  -p 8080:8080 \
  staxa-demo-go-chi-postgres
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/contacts` | List all contacts |
| `POST` | `/api/contacts` | Create a contact |
| `GET` | `/api/contacts/:id` | Get one contact |
| `PUT` | `/api/contacts/:id` | Update a contact |
| `DELETE` | `/api/contacts/:id` | Delete a contact |
| `GET` | `/healthz` | Health check |

## Deployment on Staxa

This app is designed for deployment on Staxa. Push to GitHub and create a tenant using the Go + Chi template. Staxa injects `DATABASE_URL` at runtime — no hardcoded credentials needed.
