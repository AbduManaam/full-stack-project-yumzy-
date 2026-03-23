# Docker Complete Guide – Full-Stack Project

**Full-Stack Application (Frontend + Backend + PostgreSQL)**

---

## Part 1: Quick Start

### Prerequisites
- [Docker Desktop](https://www.docker.com/products/docker-desktop/) installed
- Or: Docker Engine + Docker Compose V2

### Commands

```bash
# 1. Go to project root
cd "c:\Users\abdum\OneDrive\Desktop\New folder\Coding\Full Stack Project"

# 2. Build and start
docker compose up --build

# 3. Open in browser: http://localhost:5173

# 4. Stop
docker compose down
```

### Service URLs
| Service   | URL                     |
|-----------|-------------------------|
| Frontend  | http://localhost:5173   |
| Backend   | http://localhost:8080   |
| PostgreSQL| localhost:5432 (internal) |

---

## Part 2: Step-by-Step Setup

### Step 1: Verify Docker
```bash
docker --version
docker compose version
```

### Step 2: Optional – Set Database Password
Create `.env` in project root:
```env
POSTGRES_PASSWORD=your_secure_password
```

### Step 3: Build and Run
```bash
docker compose up --build
```

### Step 4: Stop
```bash
docker compose down
```
To remove database data: `docker compose down -v`

### Optional Commands
| Command | Purpose |
|---------|---------|
| `docker compose up -d --build` | Run in background |
| `docker compose logs -f` | Follow logs |
| `docker compose ps` | List containers |
| `docker compose build --no-cache` | Full rebuild |

---

## Part 3: What Was Changed (Docker Readiness)

### Frontend Changes
- **Api.jsx, api.service.js, Menu.jsx, UserCreate.jsx** – Replaced hardcoded URLs with `VITE_API_URL` env variable
- Default fallback: `http://localhost:8080`

### Backend Changes
- **app.yaml** – `server.host: 0.0.0.0`, added CORS and base_url
- **config.go** – AllowedOrigins, BaseURL, env overrides
- **server.go** – CORS uses config
- **email.go** – Links use configurable BaseURL
- **database.go** – Retry logic (10 attempts) for Postgres startup

### Environment Variable Overrides (Backend)
| Env Var | Purpose |
|---------|---------|
| `SERVER_HOST` | Bind address (0.0.0.0 for Docker) |
| `DATABASE_HOST` | DB host (postgres in Docker) |
| `CORS_ALLOWED_ORIGINS` | Comma-separated frontend URLs |
| `BASE_URL` | Base for email links |
| `APP_CONFIG_PATH` | Config file path |

---

## Part 4: .env Examples

### Frontend (F.E-Commerce/.env)
```env
VITE_API_URL=http://localhost:8080
```

### Backend (Backend Project/.env) – for Docker overrides
```env
SERVER_HOST=0.0.0.0
DATABASE_HOST=postgres
CORS_ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000
BASE_URL=http://localhost:8080
```

---

## Part 5: Troubleshooting

**Frontend shows "Unable to connect"**
- Check http://localhost:8080/health
- `VITE_API_URL` must be reachable from browser (e.g. http://localhost:8080)

**Backend: "connection refused" to database**
- Wait for Postgres (backend retries ~20 sec)
- Run `docker compose ps` to check postgres status

**Port already in use**
- Edit `docker-compose.yml` ports (e.g. 5174:80, 8081:8080)
- Stop local dev servers on 5173, 8080, 5432

**Rebuild after code changes**
```bash
docker compose up --build
```

---

## Part 6: Common Pitfalls

1. **VITE_API_URL** – Must be the URL the browser uses (not a Docker hostname like `backend:8080`)
2. **CORS** – Add your frontend origin to `CORS_ALLOWED_ORIGINS`
3. **Secrets** – Don’t commit `.env`; use `.gitignore`

---

## Files Created for Docker

| File | Purpose |
|------|---------|
| Backend Project/Dockerfile | Go build + runtime |
| Backend Project/.dockerignore | Exclude non-build files |
| F.E-Commerce/Dockerfile | Vite build + nginx |
| F.E-Commerce/.dockerignore | Exclude node_modules |
| docker-compose.yml | postgres + backend + frontend |
