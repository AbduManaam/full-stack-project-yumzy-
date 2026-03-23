# Docker Setup – Step-by-Step Instructions

## Prerequisites

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) installed (includes Docker Engine + Docker Compose)
- Or: Docker Engine + Docker Compose V2 installed separately

---

## Step 1: Verify Docker is Running

```bash
docker --version
docker compose version
```

Both commands should print version numbers.

---

## Step 2: Go to the Project Root

```bash
cd "c:\Users\abdum\OneDrive\Desktop\New folder\Coding\Full Stack Project"
```

Or navigate to your project root where `docker-compose.yml` and the `Backend Project` and `F.E-Commerce` folders are.

---

## Step 3: (Optional) Set Database Password

Create a `.env` file in the project root to change the default DB password:

```env
POSTGRES_PASSWORD=your_secure_password
```

If you omit this, the default from `docker-compose.yml` is used.

---

## Step 4: Build and Start All Services

```bash
docker compose up --build
```

- First run: downloads base images and builds the app (may take a few minutes)
- Later runs: uses cache and will be faster

---

## Step 5: Verify Services

| Service   | URL                     | Purpose                    |
|-----------|-------------------------|----------------------------|
| Frontend  | http://localhost:5173   | React app                  |
| Backend   | http://localhost:8080   | API (e.g. `/health`)       |
| PostgreSQL| localhost:5432          | Database (internal use)    |

Open http://localhost:5173 in a browser. The app should load and talk to the backend.

---

## Step 6: Stop the Stack

Press `Ctrl+C` in the terminal, then:

```bash
docker compose down
```

To remove the database data as well:

```bash
docker compose down -v
```

---

## Optional Commands

| Command | Purpose |
|---------|---------|
| `docker compose up -d --build` | Run in background |
| `docker compose logs -f` | Follow logs |
| `docker compose ps` | List containers |
| `docker compose down` | Stop and remove containers |
| `docker compose build --no-cache` | Rebuild images without cache |

---

## Troubleshooting

### Frontend shows "Unable to connect" or API errors
- Confirm backend is up: http://localhost:8080/health
- Check `VITE_API_URL` in the frontend build. It must be reachable from the browser (e.g. `http://localhost:8080` when using port mapping).

### Backend fails with "connection refused" to database
- Postgres may not be ready yet. Backend uses retry logic (≈20 seconds total).
- Verify postgres health: `docker compose ps` and check postgres status.

### Port already in use
- Change ports in `docker-compose.yml` (e.g. `"5174:80"` for frontend, `"8081:8080"` for backend).
- Stop any local dev servers using 5173, 8080, or 5432.

### Rebuild after code changes
```bash
docker compose up --build
```
