# Real-Time Vote Polling App

A full-stack real-time polling application built with **Go (Gin)**, **MongoDB**, **Redis** (vote caching & Pub/Sub), **WebSockets**, and **React (Vite)**.

## Tech Stack

- **Backend:** Go (`1.27+`), Gin, `mongo-driver/v2`, `go-redis/v9`, JWT (`golang-jwt/v5`), Gorilla/WebSocket
- **Frontend:** React 19, Vite, React Router, Axios
- **Databases:** MongoDB 8.0, Redis 7.4 (via Docker Compose)

## Project Structure

```text
Vote-Polling/
├── backend/
│   ├── cmd/server/       # Application entrypoint (main.go)
│   ├── config/           # Environment configuration loader
│   ├── database/         # MongoDB, Redis, and index setup
│   ├── handlers/         # HTTP & WebSocket handlers
│   ├── middleware/       # JWT auth middleware
│   ├── models/           # MongoDB data models
│   ├── realtime/         # WebSocket hub & Redis Pub/Sub subscriber
│   └── services/         # Auth, poll, and vote business logic
├── frontend/             # React + Vite client
└── docker-compose.yml    # MongoDB & Redis services
```

## Prerequisites

- [Docker](https://www.docker.com/) & Docker Compose
- [Go](https://go.dev/) (1.27+)
- [Node.js](https://nodejs.org/) (18+) & npm

## Getting Started

### 1. Start MongoDB and Redis

From the project root:

```bash
docker compose up -d
```

This starts:
- **MongoDB** on `127.0.0.1:27017`
- **Redis** on `127.0.0.1:6380`

### 2. Configure & Run the Backend

Create `backend/.env` with your environment variables:

```env
PORT=5000
MONGODB_URI=mongodb://127.0.0.1:27017
MONGODB_DATABASE=polling_db
REDIS_ADDR=127.0.0.1:6380
REDIS_PASSWORD=
REDIS_DB=0
JWT_SECRET=your-secret-key-with-at-least-32-characters
```

> **Note:** `JWT_SECRET` must be at least 32 characters long.

Run the Go server:

```bash
cd backend
go mod download
go run ./cmd/server
```

The backend will start on `http://localhost:5000`.

### 3. Run the Frontend

```bash
cd frontend
npm install
npm run dev
```

The frontend dev server will start on `http://localhost:5173`.

## API Endpoints

### Auth
- `POST /api/auth/register` — Register a new user
- `POST /api/auth/login` — Login and receive a JWT token
- `GET /api/auth/me` — Get current authenticated user *(Bearer token required)*

### Polls & Voting
- `GET /api/polls` — List all polls
- `GET /api/polls/:id` — Get a poll by ID
- `POST /api/polls` — Create a poll *(Bearer token required)*
- `PUT /api/polls/:id` — Update a poll *(Bearer token required, owner only)*
- `PATCH /api/polls/:id/close` — Close a poll *(Bearer token required, owner only)*
- `DELETE /api/polls/:id` — Delete a poll *(Bearer token required, owner only)*
- `POST /api/polls/:id/vote` — Cast a vote *(Bearer token required)*

### Real-Time & Health
- `GET /api/polls/:id/ws` — WebSocket connection for live vote updates
- `GET /health` — Server, MongoDB, and Redis health check
