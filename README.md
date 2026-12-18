# Dispatch

A project for managing device configurations with a Next.js frontend, Go backend, and PostgreSQL database.

## Requirements

- Go 1.26.5+
- Node.js 20.9+
- PostgreSQL

## Backend

Create a PostgreSQL database named `dispatch`. From the `backend` folder, run:

```sh
go run ./cmd
```

Configure `DB_USER`, `DB_PASSWORD`, `DB_HOST`, `DB_PORT`, and `DB_NAME` if needed. The API listens on port `8080` and runs database migrations at startup.

## Frontend

From the `frontend` folder, run:

```sh
npm install
npm run dev 
```

