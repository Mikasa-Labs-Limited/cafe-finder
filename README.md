# Cafe Finder — Mikasa Labs Limited

Go API + Postgres (GORM) + Next.js (TypeScript, Tailwind). Ships with a seed of 17 Nairobi cafes; add a Google key to sync live data.

## Run
    docker compose up -d db
    cd backend && go mod tidy && go run .          # API on :8080
    cd frontend && npm install && npm run dev      # web on :3000

## Live Google data (optional)
Set `GOOGLE_MAPS_API_KEY` (Places API (New) enabled), then:

    curl -X POST localhost:8080/api/admin/sync -H "Authorization: Bearer dev-admin" \
      -H "Content-Type: application/json" -d '{"query":"coffee shops Lavington Nairobi","area":"Lavington"}'

## API
- `GET /api/cafes?q=&area=&tag=&open=true&sort=rating|reviews|near&lat=&lng=`
- `GET /api/meta`
- `GET /api/health`
- `POST /api/admin/sync` (bearer `ADMIN_TOKEN`)
