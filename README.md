# ETF Oracle

A lightweight Go service that connects to PostgreSQL and exposes basic HTTP routes.  
This project will later evolve into a real‑time ETF oracle using WebSockets.

## Requirements

- Go 1.22+
- PostgreSQL running locally
- `psql` CLI installed

## Setup
### 1. Clone and install dependencies

git clone <your-repo-url> etf-oracle
cd etf-oracle
go mod tidy

### 2. Create an `.env` file

Create a file named `.env` in the project root:

DATABASE_URL=postgres://etf_user:etf_password@localhost:5432/etf_oracle?sslmode=disable

### 3. Set up PostgreSQL

Enter Postgres:

psql postgres

Inside psql:
CREATE USER etf_user WITH PASSWORD 'etf_password';
CREATE DATABASE etf_oracle OWNER etf_user;
GRANT ALL PRIVILEGES ON DATABASE etf_oracle TO etf_user;

Exit:
\q

Test your connection:
psql -U etf_user -d etf_oracle


## Migrations (Goose)

### Install Goose

go install github.com/pressly/goose/v3/cmd/goose@latest

If the `goose` command is not found, add Go binaries to your PATH:

export PATH="$PATH:$(go env GOPATH)/bin"

### Create a migration

goose create init sql

This generates a file in `migrations/` for you to edit.

### Run migrations

goose -dir ./migrations postgres "postgres://etf_user:etf_password@localhost:5432/etf_oracle?sslmode=disable" up


## Running the Server

Run directly:

go run .

Or build:

go build -o etf-oracle
./etf-oracle

Server starts on:

http://localhost:9000

## Notes

This repo currently includes:
- Basic HTTP server
- Route registration
- Postgres connection pool
- Migration support via Goose
