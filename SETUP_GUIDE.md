# Setup Guide

This guide takes a clean machine to a running CoE Examination Seating portal.
Commands are written for **Windows PowerShell** first, with notes for macOS and
Linux where they differ.

---

## 1. Prerequisites

| Tool    | Minimum version | Verification        |
| ------- | --------------- | ------------------- |
| Go      | 1.23            | `go version`        |
| Node.js | 20              | `node --version`    |
| npm     | 10              | `npm --version`     |
| MySQL   | 8.0             | `mysql --version`   |
| Git     | any recent      | `git --version`     |

The application was verified with Go 1.27.4, Node 24.15.0, npm 10.9.0 and
MySQL 8 on Windows.

---

## 2. Get the project

```powershell
git clone <repository-url>
cd seating_task
```

If you downloaded a ZIP, extract it and open a terminal in the folder that
contains `backend/` and `frontend/`.

---

## 3. Create the MySQL database

Start MySQL and connect as an account that can create databases:

```powershell
mysql -h 127.0.0.1 -P 3306 -u root -p
```

Run:

```sql
CREATE DATABASE coe_seating
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;
```

> The application connects to the database named in `DB_NAME`. You can also let
> the migration tool create it: `go run ./cmd/migrate create` connects to the
> MySQL server without selecting a schema and runs `CREATE DATABASE IF NOT EXISTS`.

### Alternative: import the provided SQL files

The repository includes a plain-SQL schema and seed for review or manual setup:

```powershell
cmd /c "mysql -h 127.0.0.1 -P 3306 -u root -p coe_seating < database\schema.sql"
cmd /c "mysql -h 127.0.0.1 -P 3306 -u root -p coe_seating < database\seed.sql"
```

Skip the Go `migrate` and `seed` commands in section 5 if you use this route.
Use either the SQL import **or** the Go commands against the same database, not
both. Details: [`database/README.md`](database/README.md).

### Optional: dedicated application user

Using `root` locally is convenient but not ideal. A dedicated user is safer:

```sql
CREATE USER 'coe_app'@'localhost' IDENTIFIED BY 'choose-a-strong-password';
GRANT ALL PRIVILEGES ON coe_seating.* TO 'coe_app'@'localhost';
FLUSH PRIVILEGES;
```

Then set `DB_USER=coe_app` and `DB_PASSWORD=...` in `backend/.env`.

---

## 4. Configure the backend

```powershell
cd backend
Copy-Item .env.example .env
```

Open `backend/.env` and set at least:

```dotenv
APP_ENV=development
PORT=8080

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_mysql_password
DB_NAME=coe_seating

JWT_SECRET=replace_with_a_random_secret_at_least_32_characters_long
JWT_EXPIRY_HOURS=12

CORS_ORIGINS=http://localhost:5173,http://127.0.0.1:5173
LOG_SQL=false
```

Generate a strong JWT secret:

```powershell
# PowerShell (writes 64 hex characters)
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$bytes = New-Object byte[] 32
$rng.GetBytes($bytes)
-join ($bytes | ForEach-Object { $_.ToString('x2') })
```

```bash
# macOS / Linux
openssl rand -hex 32
```

`JWT_SECRET` is mandatory and must be at least 32 characters. The backend exits
at startup with a clear message if it is missing or too short.

> `backend/.env` is gitignored. Never commit real credentials.

---

## 5. Install Go dependencies and migrate

```powershell
cd backend
go mod download
go run ./cmd/migrate create
go run ./cmd/migrate up
go run ./cmd/seed
```

What each command does:

| Command                   | Effect                                                        |
| ------------------------- | ------------------------------------------------------------- |
| `go run ./cmd/migrate create` | Creates `coe_seating` if it does not exist                |
| `go run ./cmd/migrate up`     | Applies every pending `*.up.sql` file in lexical order    |
| `go run ./cmd/seed`           | Inserts the deterministic development dataset             |

The server also runs pending migrations and seeds automatically when the
database is empty, so these commands are convenient but not strictly required
after a successful first run.

### Reset the database

```powershell
go run ./cmd/migrate reset   # rolls back every applied migration
go run ./cmd/migrate up      # re-applies the schema
go run ./cmd/seed            # restores demo data
```

`reset` uses the `.down.sql` files. Because MySQL commits DDL implicitly, it is
intended for local development, not production.

### Roll back one migration

```powershell
go run ./cmd/migrate down
```

---

## 6. Run the backend

```powershell
cd backend
go run ./cmd/server
```

Expected output:

```
CoE seating API listening on http://localhost:8080 (env=development)
```

Verify:

```powershell
Invoke-RestMethod http://localhost:8080/health
```

Expected:

```json
{ "status": "ok", "database": "connected" }
```

The server applies the following timeouts: 10 s header read, 30 s read/write,
90 s idle.

---

## 7. Configure and run the frontend

Open a second terminal:

```powershell
cd frontend
Copy-Item .env.example .env.local
npm install
npm run dev -- --host 127.0.0.1
```

Open <http://127.0.0.1:5173> (or <http://localhost:5173>).

`frontend/.env.example`:

```dotenv
VITE_API_BASE_URL=http://localhost:8080
```

If the API runs on another host or port, update `.env.local` and restart Vite.
Vite only exposes variables prefixed with `VITE_`.

---

## 8. Sign in

All demo accounts use **`Password@123`**. Start with:

| Role        | Email                           |
| ----------- | ------------------------------- |
| CoE admin   | `ananya.rao@iecc.edu`           |
| Student     | `aarav.sharma@student.iecc.edu` |
| Invigilator | `suresh.kumar@iecc.edu`         |

Full list: [`docs/development-credentials.md`](docs/development-credentials.md).

The login page includes one-click demo-account buttons.

---

## 9. Build and test

### Backend

```powershell
cd backend
go build ./...
go vet ./...
```

Unit tests only (no database needed):

```powershell
go test ./models ./utils
```

Full suite, including the black-box HTTP + MySQL integration tests:

```powershell
$env:TEST_DB_PORT='3306'
$env:TEST_DB_PASSWORD='your_mysql_password'
go test ./... -v
```

The integration suite creates and drops a separate schema named
`coe_seating_integration_test`, so it never touches your development data. Set
`TEST_DB_HOST`, `TEST_DB_PORT`, `TEST_DB_USER` and `TEST_DB_PASSWORD` as needed.
If MySQL is unreachable, the integration package skips instead of failing.

### Frontend

```powershell
cd frontend
npm run typecheck   # tsc -b --noEmit
npm run build       # tsc -b && vite build
```

`npm run build` writes static assets to `frontend/dist/`.

---

## 10. Troubleshooting

| Symptom | Likely cause | Fix |
| ------- | ------------ | --- |
| `JWT_SECRET is required` | `.env` missing or not loaded | Copy `.env.example` to `.env` and set a 32+ character secret |
| `Access denied for user` | Wrong `DB_USER` / `DB_PASSWORD` | Fix `backend/.env`; test with `mysql -u ... -p` |
| `Unknown database 'coe_seating'` | Schema not created | Run `go run ./cmd/migrate create` |
| `Error 1146: Table ... doesn't exist` | Migrations not applied | Run `go run ./cmd/migrate up` |
| `listen tcp :8080: bind: address already in use` | Another process owns the port | Stop it or change `PORT` in `.env` |
| Frontend shows network errors | API not running or wrong URL | Check `/health` and `VITE_API_BASE_URL` |
| CORS error in browser | Origin not allowed | Add the exact origin to `CORS_ORIGINS` and restart the backend |
| Integration tests skip | MySQL unreachable | Set `TEST_DB_*` variables or start MySQL |
| Login fails for demo user | Seed not run | Run `go run ./cmd/seed` |
| Seat chart looks empty | Exam is draft | Allocate and publish the exam first |

### Check what is listening

```powershell
Get-NetTCPConnection -LocalPort 8080 -State Listen
Get-NetTCPConnection -LocalPort 5173 -State Listen
```

### Reset a stuck browser session

The token and user profile are stored in `localStorage` under `coe.token` and
`coe.user`. Use the **Sign out** button, or clear those keys in DevTools →
Application → Local Storage.

---

## 11. Production notes

This repository is configured for local development. Before exposing it:

1. Set `APP_ENV=production` so Gin runs in release mode.
2. Generate a unique `JWT_SECRET` and inject it via a secret manager.
3. Use a dedicated MySQL user with least privilege, not `root`.
4. Terminate TLS at a reverse proxy and restrict `CORS_ORIGINS` to the real
   frontend origin.
5. Replace `localStorage` token storage with HttpOnly, `Secure`, `SameSite`
   cookies plus CSRF protection.
6. Put the API behind rate limiting and centralised logs.
7. Run `go build`, `go vet` and the test suite in CI.
8. Do not run `cmd/seed` against production data.
