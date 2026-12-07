# Project Progress

A phase-by-phase record of what was built, what was verified and which decisions
were made. This is a delivery log, not a marketing page.

---

## Phase 0 — Requirements and constraints

**Status: complete**

- Go/Gin/GORM/MySQL 8 backend with JWT and bcrypt.
- React/TypeScript/Vite/Tailwind frontend with React Router and Axios.
- Seven tables: users, exam_halls, examinations, exam_candidates,
  exam_seat_allocations, invigilator_hall_assignments, audit_logs.
- Ownership/IDOR protection, role authorization, workflow, capacity limits,
  uniqueness, soft deletion, transactions, clash detection.
- Deterministic seed: 3 admins, 15 students, 2 invigilators, 4 halls, 3 exams,
  27 candidate records, 12 published allocations.
- Documentation, ER diagram, tests, build checks and demo credentials.

---

## Phase 1 — Project scaffold

**Status: complete**

- Created `backend/` Go module `coe-seating/backend` and `frontend/` Vite project.
- Added `config`, `models`, `utils`, `apperrors`, `middleware`, `repositories`,
  `services`, `handlers`, `routes`, `database`, `seed`, `cmd/*` and `tests`.
- Added `.env.example`, `frontend/.env.example` and `.gitignore`.
- Chose the repository root as the project root.

**Verification:** `go build ./...` and `npm install` completed.

---

## Phase 2 — Database schema

**Status: complete**

- Wrote migrations `0001_users` through `0007_audit_logs`, each with `.up.sql`
  and `.down.sql`.
- Soft deletion via `status CHAR(1)`.
- Active-row uniqueness via stored generated columns and unique indexes.
- `CHECK` constraints for roles, statuses, positive capacities, layout equality
  and time order.
- Foreign keys with `ON DELETE RESTRICT / ON UPDATE RESTRICT`.

**Problem found:** MySQL rejects `ON UPDATE CASCADE` on columns referenced by
stored generated columns (error 3104). Switched all FKs to `ON UPDATE RESTRICT`.

**Verification:** migrations applied cleanly on MySQL 8; rollback and re-apply
succeeded.

---

## Phase 3 — Backend foundation

**Status: complete**

- Environment config with validation (`JWT_SECRET` ≥ 32 chars, expiry 1–168 h).
- GORM connection with configurable logging and pooling.
- Migration runner (`create`, `up`, `down`, `reset`) with `schema_migrations`.
- Idempotent seed package.
- JWT generation/parsing (HS256, issuer, expiry, method allow-list).
- Custom `Date` and `TimeOfDay` SQL/JSON types.
- Seat label generation, parsing and validation.
- Application error types and the response envelope.
- Middleware: auth with per-request user reload, role gates, CORS allow-list.

**Verification:** unit tests for models and utils pass; build and vet pass.

---

## Phase 4 — Repositories and services

**Status: complete**

- Repositories for users, halls, exams, candidates, allocations, assignments and
  audit logs, with projection structs and transactional variants.
- Hall service: create/list/get/update/delete, ownership, live-allocation guard.
- Exam service: create/list/get/update/delete, candidates, clash detection,
  cancellation.
- Allocation service: allocate, move seat, clear, publish.
- Chart service: admin/invigilator scoping, full seat grid, `my-seat`.
- Invigilator service: assign, list, remove, my-assignments.
- Dashboard service: owner-scoped stats and latest hall utilisation.
- Audit service: transactional append-only recording.

**Key decisions:**

- Publication re-validates the entire plan.
- Hall and exam rows are locked with `FOR UPDATE`.
- `allocated_count` in the chart counts only halls visible to the caller; this
  fixed an invigilator mismatch (12 vs 10).
- `published` is terminal.

---

## Phase 5 — HTTP API

**Status: complete**

- Wired all dependencies in `routes.New`.
- Registered the full assessment endpoint list, including
  `GET /coe/exams/my-seat`, `PUT /coe/exams/allocations/:id` and
  `GET /coe/exams/:id/chart`.
- Added `GET /health` with a database ping.
- Enabled `binding.EnableDecoderDisallowUnknownFields`.
- Added request size/format validation and consistent error responses.

**Verification:** end-to-end API checks passed for health, login, dashboard,
halls, exams, my-seat, invigilator assignments, ownership, role gates, allocate,
move, publish, clear, cancel, clash detection, capacity and chart scoping.

---

## Phase 6 — Frontend

**Status: complete**

- Auth context with login/logout and session restore.
- Protected routes by role with role-specific home pages.
- Axios client with Bearer interceptor and typed `ApiError`.
- Shared layout, navigation and UI primitives.
- Pages:
  - Login with demo-account buttons;
  - Admin dashboard, halls, exams, exam detail, chart, audit;
  - Student My Seat;
  - Invigilator assignments and scoped chart;
  - Not found.
- Chart seat-move interaction for admins; read-only for invigilators.
- Loading, empty and error states.

**Verification:** live UI walkthrough for all roles; `npm run build` passes.

---

## Phase 7 — Automated tests

**Status: complete**

- Added unit tests for:
  - seat prefix/labels/parsing/validation;
  - `Date` and `TimeOfDay` JSON/SQL/overlap behaviour;
  - ID, email, course code and register number validation;
  - JWT round trip, tampering, expiry and secret requirements.
- Added a black-box integration suite:
  - real `httptest` server and real Gin router;
  - real MySQL schema created, migrated, seeded and dropped;
  - 9 scenarios covering auth, roles, IDOR, hall immutability, my-seat,
    invigilator scoping, full workflow, clash detection, cancellation and audit.
- Fixed test expectation mistakes found during the pass (documented in
  `docs/testing-report.md`).

**Actual result:** 20 top-level test functions, 9 integration scenarios, 0
failures; merged backend coverage 54.9 %.

---

## Phase 8 — Documentation

**Status: complete**

- `README.md` — overview, stack, quick start, roles, workflow, API table.
- `SETUP_GUIDE.md` — installation, MySQL, migrations, run, tests, troubleshooting.
- `docs/architecture.md` — layers, request flow, design decisions, trade-offs.
- `docs/database-design.md` — ER diagram, data dictionary, indexes, constraints.
- `docs/security.md` — authN/authZ, IDOR, validation, audit, hardening.
- `docs/api-demos.md` — real request/response examples and error cases.
- `docs/testing-report.md` — commands, results, coverage, defects and fixes.
- `docs/development-credentials.md` — every seeded account and dataset.
- `docs/interview-preparation.md` — Q&A and talking points.
- `PROJECT_PROGRESS.md` — this file.
- `.gitignore` — secrets, build output, editor and OS files.

---

## Phase 9 — Final verification

**Status: complete**

| Check | Result |
| ----- | ------ |
| `go build ./...` | Pass |
| `go vet ./...` | Pass |
| `go test ./...` with MySQL | Pass (20 functions, 9 scenarios) |
| Merged coverage | 54.9 % |
| `npm run build` | Pass (TypeScript + Vite) |
| Reset → migrate → seed | Pass |
| Health endpoint | `200`, database connected |
| Admin login/dashboard | Pass |
| Student My Seat | CS302 / Hall A / `A-R01-S02` |
| Invigilator assignments/chart | Hall A only, 10 occupied |
| Admin chart | Halls A + B, 12 occupied |
| Ownership isolation | Other admin returns `404` |
| Role escalation | `403` |
| Workflow transitions | All expected `200` / `409` |
| Audit trail | Owner-scoped entries present |

**Demo state after reset:** CS301 draft (15 candidates), CS302 published
(12 candidates, 12 allocations), EC201 draft owned by Admin B.

---

## Phase 10 — Assessment packaging

**Status: complete**

- Added `database/schema.sql` (all seven tables plus `schema_migrations`) and
  `database/seed.sql` (the verified demo dataset), generated from the migrated
  and seeded MySQL schema.
- Verified both SQL files by importing them into a disposable database and
  checking all row counts and the three examination states.
- Added `database/README.md` with import, verification and recreate commands.
- Added `docs/demo-video-script.md`: a 5–8 minute recording plan covering the
  happy path, student and invigilator views, and an IDOR attempt.
- Added the “Assessment demo checklist” to `docs/api-demos.md` and re-verified
  the documented `403` IDOR, `409` illegal transition, `409` publish-from-draft
  and `409` duplicate-assignment responses against the running API.
- Re-ran the full `CS401` happy path through the API (create, add candidates,
  allocate, assign invigilator, publish) and confirmed the new seat appears for
  the student and the scoped chart appears for the invigilator.
- Reset the database after verification so the recorded demo starts from the
  known seed state.

---

## Explicitly out of scope

- Production deployment, TLS termination and container orchestration.
- Email/SMS notifications.
- Excel/CSV import/export.
- Browser automation tests and performance testing.
- Refresh tokens, password reset and account management.
- Multi-institution tenancy.

---

## Final status

The project is ready for local demonstration and code review. Every claim in the
documentation is backed by code or an observed command result.
