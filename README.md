# MerchUrFav

Single-seller, multi-artist merch store. Next.js frontend, Go backend, PostgreSQL.

## Run

```sh
cp .env.example .env        # then set a password
docker compose up -d        # database, needed by the backend
cd backend && go run ./cmd/api      # http://localhost:8080/healthz
cd frontend && npm install && npm run dev   # http://localhost:3000
```

## Layout

- `backend/cmd/api`: HTTP server
- `backend/internal`: one folder per domain, plus `integration/`
- `frontend/src/app`: one folder per page

## Sign-in

"Sign in with Google" is at `/login`. Create an OAuth client and fill the Google values in `.env` (see `.env.example`). `/admin` opens only for `ADMIN_EMAIL`. Every admin API added later must check this too.
