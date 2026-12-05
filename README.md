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
│   └── vercel.json       # Vercel SPA rewrite rules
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
FRONTEND_ORIGIN=http://localhost:5173
```

> **Notes:**
> - `JWT_SECRET` must be at least 32 characters long.
> - `FRONTEND_ORIGIN` supports comma-separated origins (used by both CORS and WebSocket origin checks) and defaults to `http://localhost:5173` if unset.
> - **MongoDB Transactions:** `DELETE /api/polls/:id` uses MongoDB multi-document transactions, which work out of the box on MongoDB Atlas. A standalone local Docker `mongo` container does not support transactions unless initialized as a replica set.

Run the Go server:

```bash
cd backend
go mod download
go run ./cmd/server
```

The backend will start on `http://localhost:5000`.

### 3. Configure & Run the Frontend

*(Optional)* Create `frontend/.env` if pointing to a custom backend URL (defaults to `http://localhost:5000/api` and derives WebSocket URL automatically):

```env
VITE_API_URL=http://localhost:5000/api
# Optional: overrides the WebSocket base URL (otherwise derived from VITE_API_URL)
# VITE_WS_URL=ws://localhost:5000
```

Install dependencies and start the dev server:

```bash
cd frontend
npm install
npm run dev
```

The frontend dev server will start on `http://localhost:5173`.

## Production Build & Deployment

### Backend (e.g., Render)
Build the binary:
```bash
cd backend
go build -o server ./cmd/server
```
Set these environment variables in your host:
- `MONGODB_URI`, `MONGODB_DATABASE` (e.g., MongoDB Atlas)
- `REDIS_ADDR`, `REDIS_PASSWORD`, `REDIS_DB`
- `JWT_SECRET` (32+ characters)
- `FRONTEND_ORIGIN` (e.g., `https://your-app.vercel.app`)
- `GIN_MODE=release`

### Frontend (e.g., Vercel)
Build the static bundle:
```bash
cd frontend
npm run build
```
When deploying to Vercel:
- Set **Root Directory** to `frontend`.
- Set `VITE_API_URL` to your deployed backend URL (e.g., `https://your-api.onrender.com/api`). WebSocket URLs (`wss://...`) are derived automatically unless `VITE_WS_URL` is set.
- `frontend/vercel.json` is included so client-side routes work on page refresh.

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
