# Testing Report

**Date:** 6 December 2026
**Environment:** Windows, Go 1.27.4, Node 24.15.0, npm 10.9.0, MySQL 8
**Database used for the suite:** disposable schema `coe_seating_integration_test`
**Result:** all checks passed

This report records commands that were actually executed and the results that
were actually observed. No test result below is estimated.

---

## 1. Summary

| Check | Command | Result |
| ----- | ------- | ------ |
| Backend build | `go build ./...` | Pass |
| Static analysis | `go vet ./...` | Pass |
| Unit + integration tests | `go test ./...` (with `TEST_DB_PORT`) | Pass |
| Test functions | — | 20 top-level functions, 0 failures |
| Integration scenarios | — | 9 scenarios, 0 failures |
| Merged backend coverage | `go tool cover -func=coverage.out` | **54.9 %** of statements in the 11 non-`cmd` packages |
| Frontend type-check + build | `npm run build` (`tsc -b && vite build`) | Pass |
| Database reset + migration + seed | `migrate reset`, `migrate up`, `seed` | Pass |

---

## 2. How to reproduce

```powershell
cd backend
$env:TEST_DB_PORT='3306'
$env:TEST_DB_PASSWORD='your_mysql_password'
go build ./...
go vet ./...
go test ./... -v
```

```powershell
# coverage (optional)
go test ./models ./utils ./tests `
  '-coverpkg=coe-seating/backend/handlers,coe-seating/backend/services,coe-seating/backend/repositories,coe-seating/backend/middleware,coe-seating/backend/routes,coe-seating/backend/models,coe-seating/backend/utils,coe-seating/backend/config,coe-seating/backend/database,coe-seating/backend/seed,coe-seating/backend/apperrors' `
  '-coverprofile=coverage.out'
go tool cover '-func=coverage.out'
```

```powershell
cd ../frontend
npm run build
```

The integration package skips when MySQL is unreachable, so unit tests remain
usable on a machine without a database:

```
--- SKIP: TestPortalEndToEnd
    api_integration_test.go:…: MySQL is not reachable …; set TEST_DB_PORT to run integration tests
```

It never falls back to mocks or an in-memory database.

---

## 3. Unit tests

### `models/seat_test.go`

| Test | What it verifies |
| ---- | ---------------- |
| `TestSeatPrefix` | Prefix derivation for `Hall A`, `Lab 204`, multi-word names, whitespace and long names |
| `TestBuildSeatLabelsIsRowMajor` | Row-major label order, zero/negative guards, label count |
| `TestParseSeatLabel` | Valid labels, whitespace trimming, case sensitivity, malformed inputs |
| `TestIsValidSeatForHall` | Row/seat bounds, prefix match, empty label |
| `TestHallSeatLabels` | `Hall.SeatLabels()` matches the layout |

### `models/types_test.go`

| Test | What it verifies |
| ---- | ---------------- |
| `TestDateJSONRoundTrip` | `YYYY-MM-DD` parsing, JSON marshal/unmarshal, invalid format |
| `TestDateSQLValueAndScan` | `driver.Valuer`, scanning `[]byte` and `time.Time`, zero value |
| `TestTimeOfDayParseAndMinutes` | `HH:MM` parsing, `HH:MM:SS` input, invalid values, minutes conversion |
| `TestTimeOfDayScan` | SQL scan of MySQL `TIME`, `nil`, unsupported type |
| `TestTimeOfDayWithin` | Half-open point-in-interval semantics, including start/end boundaries |
| `TestExaminationOverlaps` | Overlap, containment, adjacency, different-day symmetry |

### `utils/validate_test.go`

| Test | What it verifies |
| ---- | ---------------- |
| `TestParseID` | Positive IDs, whitespace, max `uint64`, rejects zero/negative/text/overflow |
| `TestValidEmail` | Normal valid addresses, rejects missing parts, spaces |
| `TestCourseAndRegisterValidation` | Course normalisation, length/character rules, register rules |
| `TestValidateExamInput` | Date/time parsing, `end > start`, past-date policy, invalid formats |

### `utils/jwt_test.go`

| Test | What it verifies |
| ---- | ---------------- |
| `TestGenerateAndParseToken` | Round trip, expiry, user ID and role claims |
| `TestParseTokenRejectsWrongSecretAndTampering` | Wrong secret, modified signature, malformed token |
| `TestParseTokenRejectsExpiredToken` | Expired token rejection |
| `TestGenerateTokenRequiresSecret` | Empty secret is refused |

**Unit test result:** `ok coe-seating/backend/models`, `ok coe-seating/backend/utils`.

---

## 4. Integration tests

File: `backend/tests/api_integration_test.go`

Each run:

1. Connects to the real MySQL server using `TEST_DB_*` variables.
2. Drops and creates `coe_seating_integration_test`.
3. Runs the real SQL migrations from `backend/migrations`.
4. Runs the real seed package.
5. Starts the real Gin router with `httptest.NewServer`.
6. Sends HTTP requests with the real `net/http` client.
7. Drops the schema in `t.Cleanup`.

No handler, service, repository, database or HTTP response is mocked.

### Scenario coverage

| # | Scenario | Key assertions |
| - | -------- | -------------- |
| 1 | Health and authentication | `/health` is `200`; no token → `401`; malformed token → `401`; `/auth/me` returns the correct admin |
| 2 | Role gates | Student → dashboard `403`; student → halls `403`; admin → `my-seat` `403` |
| 3 | Ownership isolation | Admin B reading Admin A's exam → `404`; hall → `404` |
| 4 | Hall with live allocations is immutable | Editing Hall A while allocations exist → `409` |
| 5 | Student sees only own published seats | Exactly one published seat; other students' allocations exist but are not returned |
| 6 | Invigilator scoping and counts | Exactly one assignment; one visible hall; `allocated_count = 10`, `total_occupied = 10`; student chart access → `403` |
| 7 | Full workflow | CS301 draft with 15 candidates → allocate 15 → chart shows 15 → move seat → move onto occupied seat `409` → publish → clear `409` → re-allocate `409` → delete `409` |
| 8 | Clash detection and cancellation | Two overlapping exams; adding the same student to the second → `409` with structured details; non-clashing student succeeds; cancelling a draft → `cancelled`; allocating a cancelled exam → `409` |
| 9 | Audit trail | Seeded and new actions appear (`hall.created`, `exam.published`, `allocation.generated`, `exam.cancelled`); Admin B cannot see Admin A's audit entries |

**Integration result:** `ok coe-seating/backend/tests 1.817s`.

### Observed output (abridged)

```
?    coe-seating/backend/apperrors      [no test files]
?    coe-seating/backend/config         [no test files]
...
ok   coe-seating/backend/models         1.519s
ok   coe-seating/backend/tests          1.817s
ok   coe-seating/backend/utils          1.749s
```

`--- FAIL` count: **0**.

---

## 5. Coverage

Merged profile across `models`, `utils` and `tests` with the 11 non-`cmd`
packages instrumented:

```
total:  (statements)  54.9%
```

Package-level observations:

| Package group | Coverage |
| ------------- | -------- |
| `models` (unit only) | 79.8 % |
| `utils` (unit only) | 81.1 % |
| All non-`cmd` packages via integration suite | 53.4 % |
| Merged | **54.9 %** |

Coverage is reported for transparency, not as a target. The integration suite
focuses on security boundaries, workflow transitions and data integrity rather
than line-by-line execution of every formatting helper.

---

## 6. Defects found and fixed during testing

These were found by the tests and deliberately corrected rather than hidden.

| Finding | Resolution |
| ------- | ---------- |
| `TestSeatPrefix` expected `MAI` for `Main Auditorium`, but the implementation deterministically returns `AUDITO` (last word, 6 letters max) | Corrected the test and the code comment to match the real, documented behaviour |
| `TimeOfDay.Overlaps` was named like interval-vs-interval but implemented point-in-interval | Renamed it to `Within`; clash detection keeps its explicit interval expression and is tested separately in `TestExaminationOverlaps` |
| Integration test expected two published seats for the seeded student; the seed publishes one exam containing that student | Corrected the assertion to one seat and kept a separate check that other students have allocations |
| Seat-conflict test attempted to move onto the same seat, which was a no-op rather than a conflict | Updated the test to move onto a different occupied seat |
| Initial `halls=4` seed expectation in test assumptions | Confirmed 3 halls for Admin A and 1 for Admin B; dashboard and tests assert owner-scoped counts |

No product defect remains open from this test pass.

---

## 7. Frontend checks

```powershell
cd frontend
npm run build
```

Observed output:

```
> tsc -b && vite build
vite v6.4.6 building for production...
✓ 1657 modules transformed.
dist/index.html                 0.60 kB
dist/assets/index-*.css        26.16 kB
dist/assets/index-*.js        331.95 kB
✓ built in 15.80s
```

TypeScript compilation completed with no errors. Unused imports and variables
were removed during an earlier build to satisfy the strict TypeScript settings.

---

## 8. Manual end-to-end UI checks

Performed against the real backend and Vite dev server:

| Screen | Verified |
| ------ | -------- |
| Login | Demo-account buttons, validation, successful login for all three roles |
| Admin dashboard | Stats, hall utilisation, workflow pipeline, recent audit events |
| Halls | Three owned halls, layouts, capacities, live allocation counts; edit/delete locked when appropriate |
| Exams | Status badges, schedules, candidate/allocation counts |
| Exam detail | Overview, workflow stepper, stats, record, candidates and invigilators tabs |
| Chart | Published plan, hall grid, seat buttons, summary counts |
| Audit | Events with expandable JSON payload |
| Student My Seat | Published seat with hall, row, desk and label |
| Invigilator assignments | Assigned published exam and hall |
| Invigilator chart | Scoped to Hall A only; counts match visible seats |

The invigilator chart count bug (12 vs 10) was found during this manual pass and
fixed by scoping `allocated_count` to the halls visible in the response. The
integration test now guards the fix.

---

## 9. Database reset and deterministic seed

Executed:

```powershell
$env:DB_PORT='3307'; $env:DB_PASSWORD=''; $env:DB_NAME='coe_seating'
go run ./cmd/migrate reset
go run ./cmd/migrate up
go run ./cmd/seed
```

Observed:

```
rolled back migration 0007_audit_logs
... 0001_users
migrate reset completed
applied migration 0001_users
... 0007_audit_logs
migrate up completed
seed ready: admins=3 invigilators=2 students=15 halls=4 exams=3
development seed completed
```

Post-seed API verification:

| Check | Observed |
| ----- | -------- |
| Admin dashboard | 3 halls, capacity 132, 2 exams, 27 candidates, 12 allocations |
| Hall A | capacity 60, 10 active allocations |
| Hall B | capacity 40, 2 active allocations |
| CS302 | `published`, 12 candidates, 12 allocations |
| CS301 | `draft`, 15 candidates, 0 allocations |
| Student seat | CS302, Hall A, row 1, desk 2, `A-R01-S02` |
| Invigilator chart | Hall A only, 10 occupied, `allocated_count = 10` |
| Admin chart | Halls A + B, 12 occupied, `allocated_count = 12` |

---

## 10. What is not covered

- Load/performance testing.
- Browser automation (the UI was checked manually; no Playwright/Cypress suite).
- Cross-browser matrix.
- Penetration testing.
- MySQL failover or backup/restore drills.
- Production deployment configuration.

These are documented as future work rather than claimed as completed.
