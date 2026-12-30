# MerchUrFav

Single-seller, multi-artist merch store. Next.js frontend, Go backend, PostgreSQL.

## Run

```sh
cp .env.example .env        # then set a password
docker compose up -d        # database (not used by the code yet)
cd backend && go run ./cmd/api      # http://localhost:8080/healthz
cd frontend && npm install && npm run dev   # http://localhost:3000
```

## Layout

- `backend/cmd/api`: HTTP server
- `backend/internal`: one folder per domain, plus `integration/`
- `frontend/src/app`: one folder per page

`/admin` pages have no login yet. Do not deploy before adding one.
