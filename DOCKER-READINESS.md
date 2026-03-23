# Docker Readiness Guide

## Summary of Changes

### 1. Frontend – Environment-Based API URL

| File | Change |
|------|--------|
| `Api.jsx` | `baseURL` uses `import.meta.env.VITE_API_URL \|\| "http://localhost:8080"` |
| `api.service.js` | Single `API_URL` from `VITE_API_URL` with same fallback |
| `Menu.jsx` | Categories fetch uses env-based URL instead of hardcoded `127.0.0.1:8080` |
| `UserCreate.jsx` | Uses shared `goApi` (Api.jsx) instead of direct axios with hardcoded URL |

**Behavior:** With no `.env`, `http://localhost:8080` is used. For Docker, set `VITE_API_URL` at build time.

---

### 2. Backend – Configuration Updates

| File | Change |
|------|--------|
| `app.yaml` | `server.host` set to `0.0.0.0`, CORS and `base_url` added |
| `config.go` | `AllowedOrigins`, `BaseURL`, env overrides (`SERVER_HOST`, `DATABASE_HOST`, etc.) |
| `server.go` | CORS middleware uses `cfg.CORS.AllowedOrigins` |
| `email.go` | Verification/reset links use `BaseURL` from config |
| `database.go` | Retry logic (10 attempts, 2s interval) for PostgreSQL startup |
| `main.go` | Config path overridable via `APP_CONFIG_PATH` |

---

### 3. Environment Variable Overrides

Backend reads these env vars to override `app.yaml`:

| Env Var | Purpose |
|---------|---------|
| `APP_CONFIG_PATH` | Path to config file (e.g. `/app/app.yaml`) |
| `SERVER_HOST` | Bind address (use `0.0.0.0` in Docker) |
| `SERVER_PORT` | Server port |
| `DATABASE_HOST` | DB host (use `postgres` in Docker) |
| `DATABASE_PORT`, `DATABASE_USER`, `DATABASE_PASSWORD`, `DATABASE_NAME` | DB config |
| `CORS_ALLOWED_ORIGINS` | Comma-separated allowed origins |
| `BASE_URL` | Base URL for email links |

---

## Local vs Docker

### Local Development

- **Frontend:** No `.env` or `VITE_API_URL=http://localhost:8080` – runs against local backend
- **Backend:** Uses `app.yaml` as-is; env overrides optional
- **Database:** `host: localhost` in `app.yaml`

### Docker

- **Frontend:** Set `VITE_API_URL` at build time (e.g. `http://localhost:8080` when backend is port-mapped)
- **Backend:** Set `SERVER_HOST=0.0.0.0`, `DATABASE_HOST=postgres`, and `CORS_ALLOWED_ORIGINS` via env
- **Database:** Use Docker service name `postgres` for `DATABASE_HOST`

---

## Frontend Build-Time API URL

`VITE_*` variables are replaced when you run `npm run build`. The API URL must be reachable from the **browser**, not from inside the container.

- Local: `http://localhost:8080`
- Docker (both on host): `http://localhost:8080` (or the host’s public IP if needed)
- Production: Your API domain, e.g. `https://api.yourdomain.com`

---

## Common Pitfalls

1. **Wrong `VITE_API_URL`:** If it points to a Docker-internal hostname (e.g. `backend:8080`), the browser can’t reach it. Use the URL the user’s browser uses.
2. **CORS:** Add your frontend origin(s) to `CORS_ALLOWED_ORIGINS`; otherwise requests will be blocked.
3. **Config path:** If `app.yaml` is in another path in the image, set `APP_CONFIG_PATH`.
4. **Secrets:** Do not commit real credentials. Use `.env` (and `.gitignore`) or Docker secrets in production.

---

## .env Examples

### Frontend (`F.E-Commerce/.env`)

```env
VITE_API_URL=http://localhost:8080
```

### Backend (`Backend Project/.env`)

```env
# Only needed when overriding app.yaml (e.g. in Docker)
SERVER_HOST=0.0.0.0
DATABASE_HOST=postgres
CORS_ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000
BASE_URL=http://localhost:8080
```

---

## What Still Works Locally

- `server.host: "0.0.0.0"` – binds on all interfaces; `localhost` still works for dev
- `database.host: "localhost"` – kept in `app.yaml`; override with env in Docker
- Env overrides are optional – local runs fine without them
- DB retry – small delay only if DB is already up; helps when DB starts slowly
