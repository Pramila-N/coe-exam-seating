# Interview Preparation

This document is a study guide for discussing the project. It is written in
plain language, with short answers you can expand on.

---

## 1. The 60-second pitch

> I built a full-stack seating arrangement portal for a college Controller of
> Examinations. Administrators manage halls and exams, add candidates, generate
> seat allocations, move seats, assign invigilators and publish a seating plan.
> Students see only their own published seat; invigilators see only the halls
> assigned to them.
>
> The backend is Go with Gin and GORM on MySQL 8. The frontend is React and
> TypeScript with Vite and Tailwind. The interesting parts are the guarantees:
> every mutation runs in a transaction, ownership is checked on every read and
> write, the database enforces partial uniqueness with generated columns, and
> publishing re-validates the whole plan rather than trusting the allocation
> step. There are real integration tests that start the actual HTTP server
> against a disposable MySQL schema.

---

## 2. Architecture questions

### Why a layered architecture?

Each layer has one job:

- handlers translate HTTP;
- services contain business rules and authorization;
- repositories contain SQL;
- models hold data and pure domain rules.

This keeps business rules testable and prevents SQL or HTTP details from leaking
into each other. It also makes the ownership checks easy to find: they live in
services, not scattered across handlers.

### Why not put everything in handlers?

Handlers would become long, and business rules would be duplicated across
endpoints. The publish, move-seat and cancel paths share validation and audit
logic; services let that logic be reused and tested.

### Why explicit SQL migrations instead of GORM AutoMigrate?

`AutoMigrate` is convenient but not reproducible: it does not express partial
unique indexes, generated columns or `CHECK` constraints reliably. The
assessment requires precise schema rules, so the schema is written as SQL and
reviewed like code. Migrations also give a clear upgrade path.

### Why MySQL generated columns?

I need uniqueness only among active rows. PostgreSQL has partial indexes; MySQL
does not. A stored generated column returns the real value when `status = '1'`
and `NULL` otherwise. MySQL unique indexes permit multiple `NULL`s, so deleted
rows do not block new active rows. This is how a soft-deleted seat is freed
immediately.

### Why custom `Date` and `TimeOfDay` types?

Storing a calendar date as a Go `time.Time` can shift the day when the server or
database timezone changes. `models.Date` serialises as `YYYY-MM-DD` and scans
MySQL `DATE` explicitly. `TimeOfDay` does the same for `HH:MM`. It removes a
whole class of timezone bugs.

---

## 3. Security questions

### How does authentication work?

The user posts email and password to `/auth/login`. The server compares the
password with the bcrypt hash and returns a signed JWT containing the user ID and
role. The client sends it as `Authorization: Bearer <token>`. Middleware verifies
the signature, issuer and expiry, then **reloads the user from MySQL** to reject
inactive or deleted accounts and to avoid trusting a stale role.

### Why reload the user on every request?

If the token alone were trusted, a deleted or deactivated account would remain
valid until the token expired. Reloading means deactivation takes effect
immediately. It also means a role change cannot be forged with an old token.

### How do you prevent IDOR?

Every hall and exam query is scoped by `created_by = authenticated user ID`.
Writes also compare the loaded row's `created_by` with the caller. If another
administrator's object is requested, the API returns `404`, not `403`, so it
does not confirm that the object exists. Student identity comes only from the
JWT; there is no `user_id` parameter.

### Why return 404 instead of 403 for another admin's object?

`403` says "this exists but you cannot see it". `404` says "not found". For
cross-tenant resources, `404` avoids leaking existence. It is a deliberate
information-disclosure control.

### What about XSS and `localStorage`?

The demo stores the JWT in `localStorage` for simplicity. That is readable by
JavaScript, so a successful XSS could steal it. In production I would use
short-lived access tokens in memory, refresh tokens in `HttpOnly`, `Secure`,
`SameSite` cookies, CSRF protection, and a strict CSP. I call this out as a known
limitation instead of pretending it is production-ready.

### How do you stop clients from setting status?

Status is never accepted from the request body. The workflow is driven by action
endpoints (`allocate`, `publish`, `cancel`, `clear`). The JSON decoder is also
configured to reject unknown fields, so a client cannot smuggle `exam_status` or
`user_id` into a payload.

---

## 4. Database and concurrency questions

### How do you prevent two admins allocating at the same time?

The allocation transaction locks the exam row and the hall rows with
`SELECT ... FOR UPDATE`. A second transaction blocks until the first commits,
then sees the updated status (`allocated`) and fails the workflow check. The
unique indexes are the final safety net.

### How do you prevent double-booking a seat?

Two layers:

1. The service checks whether the destination seat is already taken.
2. A partial unique index on `(examination_id, hall_id, seat_label)` for active
   rows. A duplicate-key error is translated to `409 Conflict`.

The database layer matters because application checks can race.

### Why soft delete?

History matters for an examination system. Soft deletion preserves the row and
its foreign keys, while `status = '0'` hides it from normal queries. Generated
columns let a deleted hall name, candidate, seat or assignment be reused.

### What does `ON DELETE RESTRICT` do?

It prevents deleting a parent row while children still reference it. Combined
with soft deletion, it preserves referential integrity and audit history. The
application soft-deletes children before a parent.

### Why `ON UPDATE RESTRICT` instead of `ON UPDATE CASCADE`?

Some foreign-key columns are referenced by stored generated columns. MySQL
rejects `ON UPDATE CASCADE` on those columns (error 3104). Primary keys are
never updated by the application, so `RESTRICT` has no practical downside.

---

## 5. Allocation and workflow questions

### Explain the allocation algorithm

Within one transaction:

1. Lock the exam; require `draft`.
2. Load active candidates in a stable order.
3. Lock the owner's active halls.
4. Check total capacity.
5. Walk halls in order and fill each hall row-major (`A-R01-S01`, `A-R01-S02`, …)
   until every candidate has a seat.
6. Batch-insert allocations, set the exam to `allocated`, write the audit event,
   commit.

It is deterministic, easy to explain and easy to verify.

### Why is publishing a separate step?

Allocation creates a plan; publishing makes it visible to students. Publishing
re-validates the plan because data may have changed: a hall could be deleted, a
candidate deactivated, a seat duplicated by a bug. It checks:

- every candidate has exactly one allocation;
- no student or seat is duplicated;
- every hall is active and owned by the caller;
- no hall exceeds capacity;
- every seat label exists in its layout.

Only then does it change the status and write the audit row.

### Why is `published` terminal?

Students may have seen and relied on the plan. Allowing silent edits would be
dangerous. Corrections should be a deliberate new examination or an explicit
process, not an accidental edit. Terminal state also keeps the audit story
simple.

### Explain the clash detection

When a candidate is added or an exam is rescheduled, the service loads that
student's exams on the same date and checks half-open intervals:

```
existing.start < new.end && new.start < existing.end
```

`09:00–11:00` and `11:00–13:00` are adjacent, not overlapping, so they do not
clash. The check runs inside the same transaction as the insert or update.

### Why half-open intervals?

It matches how schedules work: an exam ending at 11:00 does not occupy the
11:00 slot. It also avoids the classic "back-to-back exams falsely clash" bug.

---

## 6. API design questions

### Why a response envelope?

Every success has `{ success, message, data }`; every failure has
`{ success: false, error: { code, message, details? } }`. The frontend can handle
all responses uniformly, and error codes stay stable even if messages change.

### Why these status codes?

- `400` — the request itself is wrong.
- `401` — authentication is missing or invalid.
- `403` — authenticated but not allowed (role, assignment, write ownership).
- `404` — object missing, including another admin's object.
- `409` — the request is valid but conflicts with current state (workflow, seat,
  clash, capacity, duplicate).
- `500` — unexpected server error, details hidden.

### Why no pagination?

The assessment dataset is small and the UI loads lists directly. For a real
deployment, audit logs, candidates and exams should be paginated or cursor-based.
I would add limit/offset with a maximum page size and stable sorting.

---

## 7. Testing questions

### What did you test?

- Unit tests for seat labels, parsing, date/time types, JWT, validation and
  overlap logic.
- A black-box integration suite that starts the real router with `httptest`
  against a disposable MySQL schema, runs the real migrations and seed, and
  exercises authentication, role gates, ownership, hall immutability, my-seat,
  invigilator scoping, the full workflow, clash detection, cancellation and
  audit isolation.
- `go build`, `go vet`, and the frontend TypeScript + Vite production build.

### Why integration tests instead of mocks?

The risky parts are SQL constraints, transactions, middleware and status codes.
Mocks would not prove those. The integration suite uses the real database and
real HTTP stack. It drops its own schema so it cannot damage development data.

### How do you keep the tests isolated?

The suite creates `coe_seating_integration_test`, runs migrations and seed, and
drops it in `t.Cleanup`. It uses a separate database name and configurable
`TEST_DB_*` environment variables. If MySQL is unavailable it skips.

### What is not tested?

Load/performance, browser automation, cross-browser behaviour, penetration
testing and production deployment. The report says so explicitly.

---

## 8. Frontend questions

### How is the app structured?

`AuthContext` owns login/logout and restores the session from `localStorage`.
`ProtectedRoute` gates routes by role. `api/client.ts` centralises Axios, the
Bearer header and error mapping. Pages are grouped by role: admin, student,
invigilator, plus a shared chart page. The UI renders server data; it never
computes seat assignments.

### How does the chart work?

The API returns every seat in every visible hall, including vacant seats and
allocation IDs. The chart renders a grid. For admins, an occupied seat can be
selected and moved to a vacant seat; the server validates and persists the move.
Invigilators get a read-only grid scoped to their halls.

### How do you handle loading and errors?

A small `useApiData` hook exposes `data`, `loading`, `error` and `refetch`.
`ApiError` carries the server's code and message, so pages can show meaningful
messages such as "seat already occupied" instead of a generic failure.

---

## 9. Trade-offs to discuss honestly

| Choice | Benefit | Cost |
| ------ | ------- | ---- |
| Row-major fill | Deterministic, simple | Does not spread students or optimise hall usage |
| Soft delete | History and safe re-use | Every query must filter `status` |
| Explicit SQL migrations | Precise constraints | More verbose than AutoMigrate |
| Token in `localStorage` | Simple demo | XSS exposure |
| Terminal `published` | Integrity | Corrections need a new plan |
| Per-admin ownership | Strong isolation | No shared institutional pool yet |
| Single service process | Simple deployment | No horizontal session model |

---

## 10. What would you improve next?

1. Refresh tokens, HttpOnly cookies and server-side revocation.
2. Pagination and server-side search for large datasets.
3. CSV/Excel import of candidates and export of seating plans.
4. Configurable allocation strategies (spread across halls, avoid same
   department neighbours).
5. Optimistic concurrency with version columns.
6. Docker Compose and CI.
7. Structured logging, metrics and tracing.
8. Rate limiting on login and write endpoints.
9. Browser automation tests with Playwright.
10. Accessibility audit and keyboard navigation for the seat grid.

---

## 11. Beginner refreshers (Go and SQL)

### Go

- **Pointer vs value receiver:** services use pointers so they share repositories
  and database handles.
- **`context.Context`:** carries request cancellation and deadlines through
  handlers, services and repositories.
- **`error`:** Go returns errors explicitly; this project wraps domain errors in
  `AppError` and keeps unexpected errors internal.
- **`defer`:** used to close response bodies and database connections.
- **Struct tags:** `json:"..."` controls JSON names; `gorm:"column:..."` maps
  fields to columns; `binding:"required"` drives request validation.
- **Interfaces:** the auth middleware depends on a tiny `UserLookup` interface,
  not the whole repository package.

### SQL

- **Transaction:** a group of statements that either all commit or all roll back.
- **`SELECT ... FOR UPDATE`:** locks selected rows until the transaction ends.
- **Unique index:** the database rejects duplicate key values.
- **Generated column:** a column computed by MySQL from other columns.
- **`NULL` in a unique index:** MySQL allows multiple rows with `NULL`, which is
  the trick behind partial uniqueness.
- **`CHECK` constraint:** validates a row condition, for example
  `capacity = rows * seats_per_row`.
- **Foreign key:** enforces that a referenced row exists.
- **`EXPLAIN`:** shows how MySQL executes a query; useful when adding indexes.

---

## 12. Questions you can ask the interviewer

- How do you currently handle last-minute hall changes after publishing?
- Is seating driven by department separation, roll numbers, or randomisation?
- How many students and halls are typical per exam session?
- Do invigilators need to mark attendance or record incidents?
- What is the expected deployment environment and identity provider?
- Which parts would you want productionised first?

---

## 13. Red flags to avoid in the interview

- Do not claim the app is production-ready. Say what is implemented and what is
  explicitly out of scope.
- Do not claim the tests are exhaustive. State exactly what they cover.
- Do not say "the database can't race" without explaining the transaction and
  unique-index layers.
- Do not say "JWT is secure" without mentioning expiry, secret management, token
  storage and revocation.
- If you do not know something, say so and describe how you would find out.
