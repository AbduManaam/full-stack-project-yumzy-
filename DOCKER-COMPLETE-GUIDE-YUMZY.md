# Yumzy — Complete Dockerization Guide

A fully covered manual guide for dockerizing the Yumzy full-stack project, including volumes, Dockerfiles, Docker Compose, Docker Hub operations (tag & push), and all necessary additions.

**Project structure:**
```
Full Stack Project/
├── Backend Project/          ← Go API
├── F.E-Commerce/             ← Vite + React
├── nginx/                    ← Production reverse proxy
├── backups/                  ← Database backups
├── docker-compose.yml        ← Development
├── docker-compose.prod.yml   ← Production
├── .env                      ← Dev secrets (gitignored)
├── .env.prod                 ← Prod secrets (gitignored)
├── Makefile                  ← Helper commands
└── .gitignore                ← Updated
```

---

# Part 0 — Add Necessary Things (Checklist)

Before starting, ensure these exist. Create what’s missing.

| Item | Location | Purpose |
|------|----------|---------|
| `Backend Project/Dockerfile` | Backend root | Build Go API image |
| `Backend Project/.dockerignore` | Backend root | Exclude files from build context |
| `F.E-Commerce/Dockerfile` | Frontend root | Build React + Nginx image |
| `F.E-Commerce/nginx.conf` | Frontend root | SPA routing, gzip, caching |
| `F.E-Commerce/.dockerignore` | Frontend root | Exclude node_modules, dist, etc. |
| `nginx/` directory | Project root | Holds production nginx config |
| `nginx/nginx.conf` | nginx/ | Reverse proxy for prod |
| `backups/` directory | Project root | Store DB backups |
| `.env` | Project root | Dev environment variables |
| `.env.prod` | Project root | Prod environment variables |
| `docker-compose.yml` | Project root | Dev stack |
| `docker-compose.prod.yml` | Project root | Prod stack |
| `Makefile` | Project root | Shortcut commands |
| `.gitignore` entries | Project root | `.env`, `.env.prod`, `backups/` |

**Quick create:**
```bash
mkdir -p nginx backups
```

---

# Part 1 — Prerequisites

1. **Install Docker Desktop** (Windows/Mac) from [docker.com](https://www.docker.com)
   - Or on Ubuntu: `sudo apt-get update && sudo apt-get install -y docker.io docker-compose-plugin`
2. **Verify:**
   ```bash
   docker --version
   docker compose version
   ```
3. **Linux — start Docker:**
   ```bash
   sudo systemctl start docker
   sudo systemctl enable docker
   ```
4. **Test:**
   ```bash
   docker run hello-world
   ```

---

# Part 2 — Docker Volumes

## What are Docker volumes?

Volumes store data outside containers so it survives restarts and `docker compose down`.

### Named volumes

- Managed by Docker
- Survive `docker compose down` (removed only with `docker compose down -v`)
- Example: `postgres_data` for PostgreSQL data

### Bind mounts

- Map host directories/files into the container
- Changes on host reflect immediately in the container
- Example: `./Backend Project/app.yaml:/app/app.yaml`

### Usage in this project

| Volume | Type | Purpose |
|--------|------|---------|
| `postgres_data` | Named | Persist PostgreSQL database |
| `./Backend Project/app.yaml:/app/app.yaml` | Bind | Edit config without rebuild |
| `./nginx/nginx.conf:/etc/nginx/nginx.conf` | Bind | Prod reverse proxy config |
| `./backups:/backups` | Bind | DB backup output |

### Useful volume commands

```bash
# List volumes
docker volume ls

# Inspect a volume (path, driver, etc.)
docker volume inspect yumzy_postgres_data

# Remove unused volumes
docker volume prune

# Remove ALL data (including postgres) — use with caution
docker compose down -v
```

---

# Part 3 — config.go (Add Env Overrides)

**File:** `Backend Project/config/config.go`

In `applyEnvOverrides`, add this block before the closing `}`:

```go
	if v := os.Getenv("APP_ENV"); v != "" {
		cfg.Environment = v
	}
	if v := os.Getenv("JWT_ACCESS_SECRET"); v != "" {
		cfg.JWT.AccessSecret = v
	}
	if v := os.Getenv("JWT_REFRESH_SECRET"); v != "" {
		cfg.JWT.RefreshSecret = v
	}
	if v := os.Getenv("SMTP_HOST"); v != "" {
		cfg.SMTP.Host = v
	}
	if v := os.Getenv("SMTP_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			cfg.SMTP.Port = p
		}
	}
	if v := os.Getenv("SMTP_USERNAME"); v != "" {
		cfg.SMTP.Username = v
	}
	if v := os.Getenv("SMTP_PASSWORD"); v != "" {
		cfg.SMTP.Password = v
	}
	if v := os.Getenv("CLOUDINARY_CLOUD_NAME"); v != "" {
		cfg.Cloudinary.CloudName = v
	}
	if v := os.Getenv("CLOUDINARY_API_KEY"); v != "" {
		cfg.Cloudinary.APIKey = v
	}
	if v := os.Getenv("CLOUDINARY_API_SECRET"); v != "" {
		cfg.Cloudinary.APISecret = v
	}
```

---

# Part 4 — app.yaml (Docker-Ready + No Secrets)

**File:** `Backend Project/app.yaml`

1. Set `server.host: "0.0.0.0"`
2. Set `database.host: "postgres"` (Docker service name)
3. Replace real secrets with placeholders:
   - `jwt.access_secret`, `jwt.refresh_secret` → `"change_via_env"`
   - `smtp.username`, `smtp.password` → `"change_via_env"`
   - `cloudinary.cloud_name`, `api_key`, `api_secret` → `"change_via_env"`
4. If any real secrets were committed, rotate them (DB password, SMTP, Cloudinary)

---

# Part 5 — Backend Dockerfile

**File:** `Backend Project/Dockerfile`

Use your `go.mod` Go version (e.g. `go 1.25` → `golang:1.25-alpine`).

```dockerfile
FROM golang:1.25-alpine AS builder
RUN apk add --no-cache git
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o server ./cmd/server

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata wget
RUN addgroup -g 1001 -S appgroup && adduser -u 1001 -S appuser -G appgroup
WORKDIR /app
COPY --from=builder /app/server .
COPY --from=builder /app/app.yaml .
RUN chown -R appuser:appgroup /app
USER appuser
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=10s --start-period=40s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/health || exit 1
CMD ["./server"]
```

---

# Part 6 — Backend .dockerignore

**File:** `Backend Project/.dockerignore`

```
*.exe
*.test
*.out
vendor/
.env
.env.*
app.yaml.local
.vscode/
.idea/
.git/
*.log
Dockerfile*
docker-compose*
```

---

# Part 7 — Frontend nginx.conf (SPA)

**File:** `F.E-Commerce/nginx.conf`

```nginx
server {
    listen 80;
    server_name _;
    root /usr/share/nginx/html;
    index index.html;

    gzip on;
    gzip_vary on;
    gzip_min_length 1024;
    gzip_types text/plain text/css text/javascript application/javascript application/json image/svg+xml;

    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf)$ {
        expires 1y;
        add_header Cache-Control "public, immutable";
        try_files $uri =404;
    }

    location / {
        try_files $uri $uri/ /index.html;
    }

    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
}
```

---

# Part 8 — Frontend Dockerfile

**File:** `F.E-Commerce/Dockerfile`

```dockerfile
FROM node:20-alpine AS builder
WORKDIR /app
COPY package.json package-lock.json* ./
RUN npm ci --frozen-lockfile || npm install
COPY . .
ARG VITE_API_URL=http://localhost:8080
ENV VITE_API_URL=$VITE_API_URL
RUN npm run build

FROM nginx:1.25-alpine
RUN rm /etc/nginx/conf.d/default.conf
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html
EXPOSE 80
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:80 || exit 1
CMD ["nginx", "-g", "daemon off;"]
```

**Note:** Do **not** put `nginx.conf` in `.dockerignore` — it must be copied into the image.

---

# Part 9 — Frontend .dockerignore

**File:** `F.E-Commerce/.dockerignore`

```
node_modules/
dist/
.env
.env.*
!.env.example
.vscode/
.idea/
.git/
*.log
Dockerfile*
```

---

# Part 10 — Environment Files

**File:** `.env` (development, at project root)

```env
POSTGRES_DB=Backend
POSTGRES_USER=postgres
POSTGRES_PASSWORD=your_local_password

APP_ENV=development
DATABASE_HOST=postgres
DATABASE_PORT=5432
DATABASE_NAME=Backend
DATABASE_USER=postgres
DATABASE_PASSWORD=your_local_password

JWT_ACCESS_SECRET=local_access_secret_at_least_32_characters
JWT_REFRESH_SECRET=local_refresh_secret_at_least_32_characters

CLOUDINARY_CLOUD_NAME=your_cloud_name
CLOUDINARY_API_KEY=your_api_key
CLOUDINARY_API_SECRET=your_api_secret

SMTP_USERNAME=your@gmail.com
SMTP_PASSWORD=your_gmail_app_password

VITE_API_URL=http://localhost:8080
CORS_ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000,http://localhost:80
BASE_URL=http://localhost:8080
```

**File:** `.env.prod` (production — never commit)

```env
POSTGRES_DB=yumzy_production_db
POSTGRES_USER=yumzy_prod_user
POSTGRES_PASSWORD=GENERATE_STRONG_PASSWORD

APP_ENV=production
DATABASE_HOST=postgres
DATABASE_PORT=5432
DATABASE_NAME=yumzy_production_db
DATABASE_USER=yumzy_prod_user
DATABASE_PASSWORD=GENERATE_STRONG_PASSWORD

JWT_ACCESS_SECRET=  # openssl rand -hex 32
JWT_REFRESH_SECRET= # openssl rand -hex 32

CLOUDINARY_CLOUD_NAME=...
CLOUDINARY_API_KEY=...
CLOUDINARY_API_SECRET=...

SMTP_USERNAME=...
SMTP_PASSWORD=...

VITE_API_URL=https://api.yourdomain.com
CORS_ALLOWED_ORIGINS=https://yourdomain.com,https://www.yourdomain.com
BASE_URL=https://api.yourdomain.com
```

---

# Part 11 — .gitignore

**File:** `.gitignore` (add if missing)

```
.env
.env.prod
backups/
```

---

# Part 12 — Docker Compose (Development)

**File:** `docker-compose.yml`

```yaml
version: '3.9'

services:
  postgres:
    image: postgres:16-alpine
    container_name: yumzy_postgres
    restart: unless-stopped
    environment:
      POSTGRES_DB: ${POSTGRES_DB}
      POSTGRES_USER: ${POSTGRES_USER}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${POSTGRES_USER} -d ${POSTGRES_DB}"]
      interval: 10s
      timeout: 5s
      retries: 5
      start_period: 10s

  backend:
    build:
      context: ./Backend Project
      dockerfile: Dockerfile
    container_name: yumzy_backend
    restart: unless-stopped
    depends_on:
      postgres:
        condition: service_healthy
    environment:
      APP_ENV: ${APP_ENV}
      DATABASE_HOST: postgres
      DATABASE_PORT: ${DATABASE_PORT}
      DATABASE_NAME: ${DATABASE_NAME}
      DATABASE_USER: ${DATABASE_USER}
      DATABASE_PASSWORD: ${DATABASE_PASSWORD}
      JWT_ACCESS_SECRET: ${JWT_ACCESS_SECRET}
      JWT_REFRESH_SECRET: ${JWT_REFRESH_SECRET}
      CLOUDINARY_CLOUD_NAME: ${CLOUDINARY_CLOUD_NAME}
      CLOUDINARY_API_KEY: ${CLOUDINARY_API_KEY}
      CLOUDINARY_API_SECRET: ${CLOUDINARY_API_SECRET}
      SMTP_USERNAME: ${SMTP_USERNAME}
      SMTP_PASSWORD: ${SMTP_PASSWORD}
      CORS_ALLOWED_ORIGINS: ${CORS_ALLOWED_ORIGINS}
      BASE_URL: ${BASE_URL}
    ports:
      - "8080:8080"
    volumes:
      - "./Backend Project/app.yaml:/app/app.yaml:ro"

  frontend:
    build:
      context: ./F.E-Commerce
      dockerfile: Dockerfile
      args:
        VITE_API_URL: ${VITE_API_URL}
    container_name: yumzy_frontend
    restart: unless-stopped
    depends_on:
      - backend
    ports:
      - "80:80"

volumes:
  postgres_data:
```

**Windows:** Use forward slashes in paths (`./Backend Project/`). Docker Desktop handles them correctly.

---

# Part 13 — Production nginx.conf

**File:** `nginx/nginx.conf`

Replace `yourdomain.com` with your domain and adjust SSL paths.

```nginx
events {
    worker_connections 1024;
}

http {
    include /etc/nginx/mime.types;
    default_type application/octet-stream;
    sendfile on;
    keepalive_timeout 65;
    gzip on;
    gzip_types text/plain text/css application/json application/javascript;

    limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;
    limit_req_zone $binary_remote_addr zone=auth:10m rate=3r/s;

    server {
        listen 80;
        server_name yourdomain.com www.yourdomain.com api.yourdomain.com;
        location /.well-known/acme-challenge/ {
            root /var/www/certbot;
        }
        location / {
            return 301 https://$host$request_uri;
        }
    }

    server {
        listen 443 ssl http2;
        server_name yourdomain.com www.yourdomain.com;
        ssl_certificate /etc/nginx/ssl/live/yourdomain.com/fullchain.pem;
        ssl_certificate_key /etc/nginx/ssl/live/yourdomain.com/privkey.pem;
        ssl_protocols TLSv1.2 TLSv1.3;
        location / {
            proxy_pass http://frontend:80;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
        }
    }

    server {
        listen 443 ssl http2;
        server_name api.yourdomain.com;
        ssl_certificate /etc/nginx/ssl/live/yourdomain.com/fullchain.pem;
        ssl_certificate_key /etc/nginx/ssl/live/yourdomain.com/privkey.pem;
        location /auth/ {
            limit_req zone=auth burst=5 nodelay;
            proxy_pass http://backend:8080;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        }
        location / {
            limit_req zone=api burst=20 nodelay;
            proxy_pass http://backend:8080;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_read_timeout 60s;
        }
    }
}
```

---

# Part 14 — Docker Compose (Production)

**File:** `docker-compose.prod.yml`

Replace `yourdockerhubusername` with your Docker Hub username.

```yaml
version: '3.9'

services:
  postgres:
    image: postgres:16-alpine
    container_name: yumzy_postgres_prod
    restart: always
    environment:
      POSTGRES_DB: ${POSTGRES_DB}
      POSTGRES_USER: ${POSTGRES_USER}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./backups:/backups
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${POSTGRES_USER} -d ${POSTGRES_DB}"]
      interval: 10s
      timeout: 5s
      retries: 5
      start_period: 30s
    deploy:
      resources:
        limits:
          memory: 512M

  backend:
    image: yourdockerhubusername/yumzy-backend:latest
    container_name: yumzy_backend_prod
    restart: always
    depends_on:
      postgres:
        condition: service_healthy
    environment:
      APP_ENV: production
      DATABASE_HOST: postgres
      DATABASE_PORT: ${DATABASE_PORT}
      DATABASE_NAME: ${DATABASE_NAME}
      DATABASE_USER: ${DATABASE_USER}
      DATABASE_PASSWORD: ${DATABASE_PASSWORD}
      JWT_ACCESS_SECRET: ${JWT_ACCESS_SECRET}
      JWT_REFRESH_SECRET: ${JWT_REFRESH_SECRET}
      CLOUDINARY_CLOUD_NAME: ${CLOUDINARY_CLOUD_NAME}
      CLOUDINARY_API_KEY: ${CLOUDINARY_API_KEY}
      CLOUDINARY_API_SECRET: ${CLOUDINARY_API_SECRET}
      SMTP_USERNAME: ${SMTP_USERNAME}
      SMTP_PASSWORD: ${SMTP_PASSWORD}
      CORS_ALLOWED_ORIGINS: ${CORS_ALLOWED_ORIGINS}
      BASE_URL: ${BASE_URL}
    expose:
      - "8080"
    deploy:
      resources:
        limits:
          memory: 512M

  frontend:
    image: yourdockerhubusername/yumzy-frontend:latest
    container_name: yumzy_frontend_prod
    restart: always
    depends_on:
      - backend
    expose:
      - "80"
    deploy:
      resources:
        limits:
          memory: 128M

  nginx:
    image: nginx:1.25-alpine
    container_name: yumzy_nginx
    restart: always
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf
      - ./nginx/ssl:/etc/nginx/ssl
      - certbot_data:/var/www/certbot
    depends_on:
      - frontend
      - backend

  certbot:
    image: certbot/certbot
    volumes:
      - ./nginx/ssl:/etc/letsencrypt
      - certbot_data:/var/www/certbot

volumes:
  postgres_data:
  certbot_data:
```

---

# Part 15 — Docker Hub Operations (Tag & Push)

## Step 1 — Account & login

1. Create account at [hub.docker.com](https://hub.docker.com)
2. Login from terminal:

```bash
docker login
# Enter username and password
# Expected: Login Succeeded
```

## Step 2 — Build images (with tags)

Replace `yourdockerhubusername` with your username. Replace `v1.0.0` with your version.

**Backend:**
```bash
docker build -t yourdockerhubusername/yumzy-backend:v1.0.0 -t yourdockerhubusername/yumzy-backend:latest "./Backend Project"
```

**Frontend** (set API URL for production):
```bash
docker build --build-arg VITE_API_URL=https://api.yourdomain.com -t yourdockerhubusername/yumzy-frontend:v1.0.0 -t yourdockerhubusername/yumzy-frontend:latest "./F.E-Commerce"
```

**Verify:**
```bash
docker images | grep yumzy
```

## Step 3 — Tag (if you need to re-tag later)

```bash
docker tag yourdockerhubusername/yumzy-backend:latest yourdockerhubusername/yumzy-backend:v1.0.0
docker tag yourdockerhubusername/yumzy-frontend:latest yourdockerhubusername/yumzy-frontend:v1.0.0
```

## Step 4 — Push to Docker Hub

```bash
docker push yourdockerhubusername/yumzy-backend:v1.0.0
docker push yourdockerhubusername/yumzy-backend:latest
docker push yourdockerhubusername/yumzy-frontend:v1.0.0
docker push yourdockerhubusername/yumzy-frontend:latest
```

## Step 5 — Verify on Docker Hub

Visit `https://hub.docker.com/r/yourdockerhubusername/yumzy-backend` and confirm the images appear.

---

# Part 16 — Makefile

**File:** `Makefile`

Replace `yourdockerhubusername` with your Docker Hub username. On Windows, use WSL or Git Bash, or run the `docker compose` commands directly.

```makefile
.PHONY: dev-up dev-down dev-logs dev-rebuild-backend dev-rebuild-frontend prod-up prod-down prod-logs build-images push-images db-backup db-shell clean clean-all

DOCKER_USER=yourdockerhubusername
BACKEND_IMAGE=$(DOCKER_USER)/yumzy-backend
FRONTEND_IMAGE=$(DOCKER_USER)/yumzy-frontend
VERSION=v1.0.0

# Development
dev-up:
	docker compose --env-file .env up --build -d

dev-down:
	docker compose down

dev-logs:
	docker compose logs -f

dev-rebuild-backend:
	docker compose up -d --build backend

dev-rebuild-frontend:
	docker compose up -d --build frontend

# Production
prod-up:
	docker compose -f docker-compose.prod.yml --env-file .env.prod up -d

prod-down:
	docker compose -f docker-compose.prod.yml down

prod-logs:
	docker compose -f docker-compose.prod.yml logs -f

# Docker Hub — build and tag
build-images:
	docker build -t $(BACKEND_IMAGE):$(VERSION) -t $(BACKEND_IMAGE):latest "./Backend Project"
	docker build --build-arg VITE_API_URL=$$(grep VITE_API_URL .env.prod | cut -d '=' -f2) -t $(FRONTEND_IMAGE):$(VERSION) -t $(FRONTEND_IMAGE):latest "./F.E-Commerce"

# Docker Hub — push
push-images:
	docker push $(BACKEND_IMAGE):$(VERSION)
	docker push $(BACKEND_IMAGE):latest
	docker push $(FRONTEND_IMAGE):$(VERSION)
	docker push $(FRONTEND_IMAGE):latest

# Database
db-backup:
	docker exec yumzy_postgres pg_dump -U $$(grep POSTGRES_USER .env | cut -d '=' -f2) $$(grep POSTGRES_DB .env | cut -d '=' -f2) > ./backups/backup_$$(date +%Y%m%d_%H%M%S).sql
	@echo "Backup saved to ./backups/"

db-shell:
	docker exec -it yumzy_postgres psql -U $$(grep POSTGRES_USER .env | cut -d '=' -f2) -d $$(grep POSTGRES_DB .env | cut -d '=' -f2)

# Cleanup
clean:
	docker system prune -f
	docker volume prune -f

clean-all:
	docker compose down -v
	docker system prune -af
```

**Usage:**
```bash
make dev-up          # Start dev stack
make dev-down        # Stop dev stack
make build-images    # Build and tag for Docker Hub
make push-images     # Push to Docker Hub
make db-backup       # Backup database to ./backups/
```

---

# Part 17 — Run Development

```bash
cd "Full Stack Project"
docker compose --env-file .env up --build -d
```

**Verify:**
```bash
docker compose ps
curl http://localhost:8080/health
# Frontend: http://localhost (or http://localhost:80)
# Backend:  http://localhost:8080
```

**Stop:**
```bash
docker compose down
# Stop and remove volumes (deletes DB data):
docker compose down -v
```

---

# Part 18 — Run Production (Server)

1. Install Docker on server
2. Clone repo and create `.env.prod`
3. Generate secrets: `openssl rand -hex 32` (for JWT)
4. Pull images: `docker compose -f docker-compose.prod.yml --env-file .env.prod pull`
5. Obtain SSL certs (certbot)
6. Start: `docker compose -f docker-compose.prod.yml --env-file .env.prod up -d`

---

# Part 19 — Update Production (New Version)

1. Build new images locally with new tag (e.g. v1.1.0)
2. Push to Docker Hub
3. On server: `docker compose -f docker-compose.prod.yml --env-file .env.prod pull`
4. Restart: `docker compose -f docker-compose.prod.yml --env-file .env.prod up -d`

---

# Quick Reference

| Topic | Section |
|-------|---------|
| Add necessary things | Part 0 |
| Volumes (named, bind, inspect) | Part 2 |
| config.go env overrides | Part 3 |
| app.yaml security | Part 4 |
| Backend Dockerfile | Part 5 |
| Frontend Dockerfile | Part 8 |
| Docker Compose dev | Part 12 |
| Docker Compose prod | Part 14 |
| Docker Hub (tag & push) | Part 15 |
| Makefile | Part 16 |
