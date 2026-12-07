# CoE Examination Seating Arrangement Portal

A full-stack web application for a college **Controller of Examinations (CoE)** to
manage exam halls, examinations, candidates, seat allocations, invigilator
assignments, seating charts and a tamper-evident audit trail.

The project was built for a technical assessment and is intended to be runnable
locally, reviewed end to end, and demonstrated without any private services.

---

## Highlights

- **Three role-based portals** — CoE administrator, student and invigilator.
- **Examination lifecycle** — `draft → allocated → published`, with
  `draft/allocated → cancelled` and `allocated → draft` via clearing allocations.
- **Deterministic seat allocation** — row-major seat labels (`A-R01-S01`) generated
  from the hall layout; halls and candidates are locked inside a transaction.
- **Publication gate** — the server re-validates every seat, student, hall owner
  and capacity before an exam can be published.
- **Same-day clash detection** — half-open time intervals prevent a student from
  being scheduled for overlapping examinations.
- **Object-level authorization** — administrators only see their own halls and
  exams; students see only their own published seat; invigilators see only the
  halls assigned to them.
- **Soft deletion everywhere** — `status CHAR(1)` with MySQL generated columns and
  partial unique indexes, so deleted rows never block re-use of a name, seat or
  register number.
- **Audit trail** — every mutation is recorded in `audit_logs` inside the same
  transaction.
- **No mocks in the integration suite** — tests start the real Gin router against a
  disposable MySQL schema.

---

## Assessment deliverables

| Requirement | Where to look |
| ----------- | ------------- |
| GitHub repository with runnable README (DB, API, UI) | This file + [`SETUP_GUIDE.md`](SETUP_GUIDE.md) |
| SQL schema and seed data (2–3 users per role) | [`database/schema.sql`](database/schema.sql), [`database/seed.sql`](database/seed.sql), [`backend/migrations/`](backend/migrations) |
| Working UI for the role-based flows | React app in [`frontend/`](frontend/) — admin, student and invigilator portals |
| Happy path, IDOR `403`, illegal transition / double-submit in `docs/api-demos.md` | [`docs/api-demos.md`](docs/api-demos.md) — “Assessment demo checklist” |
| 5–8 minute demo video | Script and shot list in [`docs/demo-video-script.md`](docs/demo-video-script.md) |

The seeded dataset contains **3 CoE administrators, 15 students and 2
invigilators**, so every role has more than the required two accounts.

---

## Technology stack

| Layer      | Technology                                                                 |
| ---------- | -------------------------------------------------------------------------- |
| Backend    | Go 1.23+, Gin 1.10, GORM 1.25, MySQL 8 (`gorm.io/driver/mysql`)             |
| Auth       | JWT HS256 (`golang-jwt/jwt/v5`), bcrypt (`golang.org/x/crypto`)             |
| Config     | `godotenv`                                                                  |
| Frontend   | React 18, TypeScript 5.7, Vite 6, Tailwind CSS 3, React Router 6, Axios     |
| Icons      | Lucide React                                                                |
| Database   | MySQL 8.0+ with explicit SQL migrations (no `AutoMigrate`)                  |

---

## Repository layout

```
seating_task/
├── backend/
│   ├── cmd/
│   │   ├── server/          # HTTP API entrypoint
│   │   ├── migrate/         # create | up | down | reset
│   │   └── seed/            # deterministic development dataset
│   ├── config/              # environment loading and validation
│   ├── database/            # GORM connection, migration runner, seed hook
│   ├── migrations/          # 0001 … 0007 .up.sql / .down.sql
│   ├── models/              # entities, custom DATE/TIME types, seat rules
│   ├── repositories/        # SQL projections and transactional data access
│   ├── services/            # business rules, authorization, audit recording
│   ├── handlers/            # Gin handlers and the response envelope
│   ├── middleware/          # JWT authentication, role gates, CORS
│   ├── routes/              # dependency graph and route registration
│   ├── seed/                # development fixtures
│   ├── tests/               # black-box HTTP + MySQL integration suite
│   ├── utils/               # JWT, validation, JSON helpers
│   └── .env.example
├── database/
│   ├── schema.sql           # complete MySQL 8 DDL
│   ├── seed.sql             # deterministic demo data
│   └── README.md            # import and verification notes
├── frontend/
│   ├── src/
│   │   ├── api/             # Axios client and TypeScript API types
│   │   ├── auth/            # session context and protected routes
│   │   ├── components/      # layout and shared UI primitives
│   │   ├── pages/           # admin, student, invigilator and chart screens
│   │   └── lib/             # formatting and data-loading hooks
│   └── .env.example
├── docs/
│   ├── architecture.md
│   ├── database-design.md
│   ├── security.md
│   ├── api-demos.md
│   ├── demo-video-script.md
│   ├── testing-report.md
│   ├── development-credentials.md
│   └── interview-preparation.md
├── README.md
├── SETUP_GUIDE.md
├── PROJECT_PROGRESS.md
└── .gitignore
```

---

## Quick start

Full instructions, including MySQL setup and troubleshooting, are in
[`SETUP_GUIDE.md`](SETUP_GUIDE.md).

### 1. Database

```sql
CREATE DATABASE coe_seating CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

The Go commands below create the schema and seed automatically. If you prefer
plain SQL, import the verified files instead:

```bash
mysql -u root -p coe_seating < database/schema.sql
mysql -u root -p coe_seating < database/seed.sql
```

See [`database/README.md`](database/README.md) for details and verification
queries. Use either the SQL import **or** the Go commands, not both against the
same database.

### 2. Backend

```bash
cd backend
cp .env.example .env          # then set DB_PASSWORD and JWT_SECRET
go mod download
go run ./cmd/migrate create
go run ./cmd/migrate up
go run ./cmd/seed
go run ./cmd/server
```

The API listens on `http://localhost:8080` and exposes `GET /health`.

### 3. Frontend

```bash
cd frontend
cp .env.example .env.local
npm install
npm run dev
```

Open `http://localhost:5173`. The Vite dev server expects the API at
`http://localhost:8080` by default.

---

## Demo accounts

All seeded accounts use the password **`Password@123`**.

| Role        | Email                            | Name            |
| ----------- | -------------------------------- | --------------- |
| CoE admin   | `ananya.rao@iecc.edu`            | Dr. Ananya Rao   |
| CoE admin   | `vikram.menon@iecc.edu`          | Prof. Vikram Menon |
| CoE admin   | `meera.iyer@iecc.edu`            | Dr. Meera Iyer   |
| Student     | `aarav.sharma@student.iecc.edu`  | Aarav Sharma     |
| Invigilator | `suresh.kumar@iecc.edu`          | Suresh Kumar     |

The complete list is in
[`docs/development-credentials.md`](docs/development-credentials.md).

> These are development-only credentials. Never reuse them in production.

---

## What each role can do

### CoE administrator

- Dashboard with hall utilisation, examination pipeline and recent audit events.
- Create, edit and soft-delete halls (editing is blocked while live allocations
  exist).
- Create examinations; add candidates with clash detection.
- Generate allocations, move individual seats, clear allocations, publish or
  cancel an examination.
- Assign and remove invigilators per hall.
- View the full seating chart and the audit log.
- Scoped to the halls and examinations they own.

### Student

- See published examinations and the exact hall, row, desk and seat label.
- Cannot see other students' data or access the staff chart API.

### Invigilator

- See only published examinations to which they are assigned.
- See only the halls assigned to them in the seating chart.

---

## Examination workflow

```
          ┌───────────┐   allocate    ┌────────────┐   publish   ┌────────────┐
          │   draft   │ ────────────► │ allocated  │ ──────────► │ published  │
          └───────────┘               └────────────┘             └────────────┘
                │                            │                          │
                │ cancel                     │ cancel                   │ terminal
                ▼                            ▼                          ▼
          ┌───────────┐               ┌───────────┐
          │ cancelled │               │ cancelled │
          └───────────┘               └───────────┘

  allocated ── clear allocations ──► draft
```

- `published` is terminal: the plan can no longer be edited, cleared, cancelled or
  deleted.
- Candidates and exam metadata can only be changed while the exam is `draft`.
- A cancelled exam cannot be allocated or published.

---

## API surface

All routes are prefixed with `/coe` except health and authentication. Every
response uses a consistent envelope:

```json
{ "success": true, "message": "...", "data": { } }
```

```json
{ "success": false, "error": { "code": "conflict", "message": "..." } }
```

| Method | Path                                       | Role        | Purpose                              |
| ------ | ------------------------------------------ | ----------- | ------------------------------------ |
| GET    | `/health`                                  | public      | Liveness and database connectivity   |
| POST   | `/auth/login`                              | public      | Issue a JWT                          |
| GET    | `/auth/me`                                 | any         | Current profile                      |
| GET    | `/coe/dashboard`                           | admin       | Aggregated stats and audit preview   |
| GET    | `/coe/audit-logs`                          | admin       | Audit trail (owner-scoped)           |
| GET    | `/coe/students`                            | admin       | Student directory                    |
| GET    | `/coe/invigilators`                        | admin       | Invigilator directory                |
| POST   | `/coe/halls`                               | admin       | Create hall                          |
| GET    | `/coe/halls`                               | admin       | List owned halls                     |
| GET    | `/coe/halls/:id`                           | admin       | Hall detail                          |
| PUT    | `/coe/halls/:id`                           | admin       | Update hall                          |
| DELETE | `/coe/halls/:id`                           | admin       | Soft-delete hall                     |
| POST   | `/coe/exams`                               | admin       | Create examination                   |
| GET    | `/coe/exams`                               | admin       | List owned examinations              |
| GET    | `/coe/exams/my-seat`                       | student     | Published seat(s) for the caller     |
| GET    | `/coe/exams/:id`                           | admin       | Examination detail                   |
| PUT    | `/coe/exams/:id`                           | admin       | Update draft examination             |
| DELETE | `/coe/exams/:id`                           | admin       | Soft-delete draft/cancelled exam     |
| POST   | `/coe/exams/:id/cancel`                    | admin       | Cancel draft or allocated exam       |
| POST   | `/coe/exams/:id/candidates`                | admin       | Add candidates (bulk, clash-checked) |
| GET    | `/coe/exams/:id/candidates`                | admin       | List candidates                      |
| POST   | `/coe/exams/:id/allocate`                  | admin       | Generate seat allocations            |
| PUT    | `/coe/exams/allocations/:id`               | admin       | Move a seat                          |
| DELETE | `/coe/exams/:id/allocations`               | admin       | Clear allocations, return to draft   |
| POST   | `/coe/exams/:id/publish`                   | admin       | Validate and publish                 |
| GET    | `/coe/exams/:id/chart`                     | admin / invigilator | Seating chart               |
| POST   | `/coe/exams/:id/invigilators`              | admin       | Assign invigilator to hall           |
| GET    | `/coe/exams/:id/invigilators`              | admin       | List assignments                     |
| DELETE | `/coe/exams/:id/invigilators/:assignment_id` | admin     | Remove assignment                    |
| GET    | `/coe/invigilator/assignments`             | invigilator | Own published assignments            |

Request and response examples, including `curl` commands, are in
[`docs/api-demos.md`](docs/api-demos.md).

---

## Testing and build results

Verified on the development machine:

| Check                         | Command                                              | Result |
| ----------------------------- | ---------------------------------------------------- | ------ |
| Go build                      | `go build ./...`                                     | Pass   |
| Go vet                        | `go vet ./...`                                       | Pass   |
| Go tests (unit + integration) | `go test ./...` with `TEST_DB_PORT`                  | Pass — 20 test functions, 9 integration scenarios |
| Frontend type-check and build | `npm run build` (`tsc -b && vite build`)             | Pass   |

The integration suite uses a disposable database, runs the real migrations and
seed, starts the real router with `httptest`, and drops the schema afterwards.
If MySQL is unreachable the suite skips with an explanatory message instead of
failing the unit tests. Details are in
[`docs/testing-report.md`](docs/testing-report.md).

---

## Documentation

| Document | Contents |
| -------- | -------- |
| [`SETUP_GUIDE.md`](SETUP_GUIDE.md) | Installation, MySQL setup, commands, troubleshooting |
| [`docs/architecture.md`](docs/architecture.md) | Layers, request flow, key design decisions |
| [`docs/database-design.md`](docs/database-design.md) | Tables, relationships, indexes, ER diagram |
| [`docs/security.md`](docs/security.md) | Authentication, authorization, IDOR, audit, hardening |
| [`docs/api-demos.md`](docs/api-demos.md) | End-to-end `curl` walkthrough, happy path, IDOR `403`, illegal transition and double-submit |
| [`docs/demo-video-script.md`](docs/demo-video-script.md) | 5–8 minute recording script and shot list |
| [`database/README.md`](database/README.md) | Plain-SQL schema/seed import and verification |
| [`docs/testing-report.md`](docs/testing-report.md) | Actual commands, results and scenario coverage |
| [`docs/development-credentials.md`](docs/development-credentials.md) | Seeded users and deterministic data |
| [`docs/interview-preparation.md`](docs/interview-preparation.md) | Design Q&A and talking points |
| [`PROJECT_PROGRESS.md`](PROJECT_PROGRESS.md) | Phase-by-phase build log |

---

## Scope and known limitations

- Designed for a single-institution local deployment; there is no multi-tenant
  isolation beyond the per-administrator ownership rule.
- No email, SMS or file upload features.
- The frontend stores the JWT in `localStorage`, which is acceptable for this
  assessment demo but should be replaced with an HttpOnly cookie + CSRF strategy
  for a production deployment.
- MySQL 8.0+ is required because the schema uses generated columns and `CHECK`
  constraints.
- The application does not include a production reverse proxy, TLS termination or
  container orchestration.

---

## License

This project was produced for a hiring technical assessment. No license is
granted for redistribution unless agreed separately.
