# Architecture

This document describes how the CoE Examination Seating portal is structured,
how a request travels through the system, and why the main design decisions were
made.

---

## 1. Goals and constraints

| Goal | How it is addressed |
| ---- | ------------------- |
| Correct seat allocation | Deterministic row-major algorithm inside a database transaction; publication re-validates the plan |
| No cross-administrator data leaks | Every hall/exam query is scoped by `created_by`; ownership is re-checked on writes |
| No student data exposure | Student identity comes only from the JWT; the staff chart is not available to students |
| Reliable workflow | Status transitions are server-controlled; `published` is terminal |
| Auditable changes | Every mutation writes `audit_logs` in the same transaction |
| Reproducible schema | Explicit SQL migrations, no `AutoMigrate` |
| Predictable API | One success/error envelope, stable JSON field names, correct HTTP status codes |

---

## 2. High-level structure

```mermaid
flowchart LR
    subgraph Browser
        UI[React + TypeScript]
        LS[(localStorage<br/>token + profile)]
    end

    subgraph Go API
        R[Gin router + middleware]
        H[Handlers]
        S[Services]
        P[Repositories]
        A[Audit service]
    end

    DB[(MySQL 8)]

    UI -->|Axios + Bearer JWT| R
    UI <--> LS
    R --> H --> S --> P --> DB
    S --> A --> P
```

The backend is a conventional layered application:

```
HTTP → middleware → handler → service → repository → MySQL
```

- **Middleware** authenticates the JWT, loads the current user and enforces role
  gates. It never trusts role or identity claims without a database lookup.
- **Handlers** parse and validate request shape, call one service method, and
  serialise the result through the shared response envelope.
- **Services** own business rules: ownership checks, workflow transitions,
  capacity checks, clash detection, allocation, seat moves and audit recording.
  Each multi-step mutation runs in a GORM transaction.
- **Repositories** contain SQL/GORM queries and projection structs. They do not
  make authorization decisions.
- **Models** hold database entities plus small value types (`Date`, `TimeOfDay`)
  and pure seat-layout logic.

Dependencies are wired explicitly in `backend/routes/routes.go`. There is no
global singleton and no service locator, which keeps tests able to construct the
full router against any database.

---

## 3. Request lifecycle

Example: `POST /coe/exams/42/publish`

1. **CORS** middleware applies the configured origin allow-list.
2. **Auth** middleware parses `Authorization: Bearer <jwt>`:
   - verifies signature, issuer and expiry;
   - loads the user by ID from MySQL;
   - rejects missing, inactive or soft-deleted accounts with `401`.
3. **RequireRole(admin)** rejects other roles with `403`.
4. **Handler** parses `:id`, calls `AllocationService.Publish`.
5. **Service** opens a transaction and locks the exam row with `FOR UPDATE`.
6. Ownership is checked (`exam.created_by == actor.id`).
7. Status must be `allocated`.
8. Candidates and allocations are locked and cross-checked:
   - every candidate has exactly one allocation;
   - no duplicate students or seats;
   - every hall is active, owned by the actor and within capacity;
   - every seat label exists in its hall layout.
9. On success the exam becomes `published`, an audit row is inserted and the
   transaction commits.
10. **Handler** returns `200` with `{ success, message, data }`.
11. Any `apperrors.AppError` is rendered with its intended status; unexpected
    errors are logged and returned as a generic `500`.

---

## 4. Data and domain model

Seven tables:

- `users`
- `exam_halls`
- `examinations`
- `exam_candidates`
- `exam_seat_allocations`
- `invigilator_hall_assignments`
- `audit_logs`

The full schema, index strategy and ER diagram are in
[`database-design.md`](database-design.md).

### Custom date/time types

`models.Date` and `models.TimeOfDay` isolate MySQL `DATE`/`TIME` from Go and
JSON:

- `Date` always serialises as `YYYY-MM-DD`, never as a timezone-shifted
  timestamp.
- `TimeOfDay` always serialises as `HH:MM`.
- Both implement `driver.Valuer`, `sql.Scanner`, `json.Marshaler` and
  `json.Unmarshaler`.

This prevents a common class of bugs where an exam date changes when a server in
another timezone reads it.

### Seat labels

A hall layout is `rows × seats_per_row`, with `capacity = rows × seats_per_row`
enforced by a `CHECK` constraint. Seat labels are generated row-major:

```
Hall A, 2 rows × 3 seats → A-R01-S01, A-R01-S02, A-R01-S03,
                           A-R02-S01, A-R02-S02, A-R02-S03
```

The prefix comes from the hall name's last word (`Hall A` → `A`, `Lab 204` →
`204`). Uniqueness is enforced per examination and hall, not globally, so two
halls may safely share a prefix.

`models.ParseSeatLabel` and `models.IsValidSeatForHall` are used both by seat
moves and by publication validation.

---

## 5. Allocation algorithm

`AllocationService.Allocate`:

1. Locks the exam row.
2. Requires status `draft`.
3. Loads active candidates ordered deterministically.
4. Locks all active halls owned by the actor (`FOR UPDATE`).
5. Compares candidate count with total capacity and returns `400` with a
   shortage breakdown if insufficient.
6. Walks halls in a stable order and fills each hall's labels row-major until
   every candidate has a seat.
7. Inserts allocations in a batch and changes the exam to `allocated`.
8. Records an `allocation.generated` audit event.
9. Returns a summary containing per-hall occupancy, vacancy and utilisation.

Because the exam and halls are locked, concurrent allocation or hall mutation
cannot interleave. Database unique constraints are the final safety net if two
transactions still race.

### Moving a seat

`PUT /coe/exams/allocations/:id` is allowed only while the exam is `allocated`.
The service:

- locks the allocation, exam and destination hall;
- verifies ownership of both the exam and the hall;
- verifies the seat exists in the destination layout;
- verifies the candidate is still active;
- verifies the seat is not already taken by another allocation;
- updates the allocation and writes an `allocation.moved` audit event.

---

## 6. Workflow state machine

```
draft ──allocate──► allocated ──publish──► published (terminal)
  │                     │
  │ cancel              │ cancel
  ▼                     ▼
cancelled            cancelled

allocated ──clear──► draft
```

Rules enforced in services:

| Action | Allowed from | Additional checks |
| ------ | ------------ | ----------------- |
| Update exam | `draft` | Re-run candidate clash detection |
| Add candidates | `draft` | Active students, unique register number, same-day clash |
| Allocate | `draft` | Candidates > 0, enough capacity |
| Move seat | `allocated` | Hall/seat ownership, seat validity, not occupied |
| Clear | `allocated` | Soft-deletes allocations and returns to `draft` |
| Publish | `allocated` | Full re-validation of candidates, seats and halls |
| Cancel | `draft` or `allocated` | Soft-deletes allocations if allocated |
| Delete | `draft` or `cancelled` | Soft-deletes dependants first |
| Edit hall | anytime | Blocked if any live allocation references it |

The client never sends a status field. `binding.EnableDecoderDisallowUnknownFields`
is enabled globally, so unknown JSON properties such as `exam_status` or
`user_id` are rejected instead of silently ignored.

---

## 7. Clash detection

For every student added to an exam (or when an exam is rescheduled), the service
loads that student's active candidacies on the same date in other exams and
compares time windows using half-open intervals:

```
overlap = existing.start < new.end && new.start < existing.end
```

Consequences:

- `09:00–11:00` and `11:00–13:00` do **not** clash.
- `09:00–12:00` and `11:00–13:00` do clash.
- Different dates never clash.
- The check runs inside the transaction that inserts or updates the rows.

---

## 8. Error model

`apperrors.AppError` carries:

- HTTP status
- stable machine-readable code (`unauthorized`, `forbidden`, `not_found`,
  `conflict`, `bad_request`, `internal`)
- safe human message
- optional structured details (used for clash lists, capacity shortages and
  publication failures)

`handlers.respondError` is the single error boundary. Known application errors
are returned as-is; everything else is logged and collapsed into a generic
`500`, so SQL and stack details never leak to clients.

Notable status codes:

| Situation | Status |
| --------- | ------ |
| Missing/invalid token, inactive user | `401` |
| Wrong role, or caller does not own the object | `403` |
| Object does not exist **or is owned by someone else** | `404` |
| Invalid workflow transition, capacity shortage, clash, seat conflict | `409` |
| Malformed payload or invalid field | `400` |

Returning `404` for another administrator's object avoids confirming that the
object exists.

---

## 9. Audit trail

`AuditService.Record` inserts an `audit_logs` row using the caller's transaction.
Events include:

`hall.created`, `hall.updated`, `hall.deleted`, `exam.created`, `exam.updated`,
`exam.deleted`, `exam.cancelled`, `exam.published`, `candidates.added`,
`allocation.generated`, `allocation.moved`, `allocation.cleared`,
`invigilator.assigned`, `invigilator.unassigned`.

`details` is stored as MySQL `JSON`. The API returns it as a JSON-encoded
string, and the frontend pretty-prints that string for readability.

Audit reads are owner-scoped: an administrator sees only entries they created.
There is no update or delete API for audit rows.

---

## 10. Frontend architecture

```
src/
├── api/client.ts       Axios instance, JWT interceptor, typed endpoint functions
├── api/types.ts        TypeScript mirrors of API responses and inputs
├── auth/AuthContext    Login, logout, session restore, role home mapping
├── auth/ProtectedRoute Role-gated route wrapper
├── components/Layout   Sidebar, header, role-aware navigation
├── components/ui       Buttons, cards, badges, modal, spinner, inputs
├── lib/useApiData      Loading/error/refetch hook
├── lib/format          Date/time/percentage formatters
└── pages/              Login, admin, student, invigilator, chart, not-found
```

- The access token and public profile are stored in `localStorage` under
  `coe.token` and `coe.user`.
- `client.ts` attaches `Authorization: Bearer …` to every request and maps
  failures to a typed `ApiError` carrying the server's code and message.
- `ProtectedRoute` redirects unauthenticated users to `/login` and users with the
  wrong role to their own home page.
- The UI never computes allocations. It renders the server's seat grid, summary
  counts and available actions.
- Admin-only actions are hidden for other roles, but the backend remains the
  authority for authorization.

Role homes:

| Role | Home |
| ---- | ---- |
| `coe_admin` | `/admin` |
| `student` | `/seats` |
| `invigilator` | `/invigilator` |

---

## 11. Concurrency and consistency

- Every mutation runs in `db.Transaction`.
- Rows that drive invariants are loaded with `FOR UPDATE` (exam, halls,
  allocations, candidates).
- Batch inserts use a single `CreateBatch` call.
- Unique indexes on generated columns enforce:
  - one active hall name per owner;
  - one active candidate per student per exam;
  - one active candidate register number per exam;
  - one active allocation per student per exam;
  - one active allocation per seat per exam/hall;
  - one active invigilator assignment per exam/hall/invigilator.
- Duplicate-key errors are translated to `409 Conflict` rather than leaking SQL
  errors.

---

## 12. Deliberate trade-offs

| Decision | Why | Cost |
| -------- | --- | ---- |
| Explicit SQL migrations | Reviewable, reproducible schema; assessment requires precise constraints | More files than `AutoMigrate` |
| Generated nullable columns for partial uniqueness | MySQL lacks filtered unique indexes | Slightly more complex schema |
| Soft delete via `status` | Preserves history and referential integrity | Every query must filter `status = '1'` |
| Ownership on halls and exams | Prevents IDOR between administrators | Shared institutional data needs a future ownership model |
| JWT in `localStorage` | Simple demo UX | Not ideal against XSS; cookie strategy recommended for production |
| One allocation strategy | Deterministic and easy to verify | Does not optimise hall usage or spread students |
| `published` is terminal | Protects candidates from silent changes | Corrections require a new examination |

---

## 13. Possible next steps

- Pagination for audit logs and large candidate lists.
- Configurable allocation strategy (fill one hall, spread evenly, department
  separation).
- Excel/CSV import for candidates and export of seating plans.
- Refresh tokens and HttpOnly cookie sessions.
- Optimistic concurrency with version columns.
- Metrics, structured logging and tracing.
- Docker Compose for one-command local startup.
