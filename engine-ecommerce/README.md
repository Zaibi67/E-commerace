# Engine Store — Full-stack E-commerce Starter

Stack: Next.js + TypeScript + Tailwind, Go + Gin REST API, Python seeder, PostgreSQL.

## Run locally
1. Copy `.env.example` to `.env`.
2. Start database: `docker compose up -d postgres`
3. API: `cd backend && go mod tidy && go run .` (port 8080)
4. Seed data from project root: `pip install -r scripts/requirements.txt && python scripts/seed.py`
5. Frontend: `cd frontend && npm install && npm run dev` (port 3000)

Open http://localhost:3000. Register through Signup. API health: http://localhost:8080/health.

## Pages
Home, About, Contact us, Blog, Login, Signup, Account.

## API
GET /health, GET /api/products, GET /api/blog, POST /api/contact,
POST /api/auth/signup, POST /api/auth/login, GET /api/auth/me (Bearer JWT).

This is a development starter. Before production add HTTPS, strong secrets, email verification,
password reset, rate limiting, order/cart/checkout, payment integration, image storage, tests,
backups and monitoring.
