# Demo Video Script (5–8 minutes)

A recording plan for the assessment video. It covers the **happy path** through
the UI and **one IDOR attempt**, with an optional illegal-transition check. All
data comes from the real API and MySQL database; nothing is mocked.

Target length: **6–7 minutes**. Keep the browser at 100% zoom and a 1440×900 or
1920×1080 window so the tables and seat chart are readable.

---

## Pre-flight (do this before recording)

1. Reset to the known seed state so IDs and counts match this script:

   ```powershell
   cd backend
   go run ./cmd/migrate reset
   go run ./cmd/migrate up
   go run ./cmd/seed
   ```

2. Start the API and UI in two terminals:

   ```powershell
   # terminal 1
   cd backend
   go run ./cmd/server
   ```

   ```powershell
   # terminal 2
   cd frontend
   npm run dev -- --host 127.0.0.1
   ```

3. Verify:

   ```powershell
   Invoke-RestMethod http://localhost:8080/health
   ```

   Expected: `status: ok`, `database: connected`.

4. Open <http://127.0.0.1:5173> in a clean browser profile. Keep a second
   **incognito/private** window ready for Admin B. Do not show `.env`, tokens or
   terminal history containing secrets.

5. Prepare one terminal at the repository root for the IDOR `curl` at 05:30.

Demo password for every account: **`Password@123`**

| Role | Email |
| ---- | ----- |
| Admin A | `ananya.rao@iecc.edu` |
| Admin B | `vikram.menon@iecc.edu` |
| Student | `aarav.sharma@student.iecc.edu` |
| Invigilator | `suresh.kumar@iecc.edu` |

---

## Timeline

### 00:00–00:30 — Introduction

**Show:** the login page.

**Say:**

> This is the CoE Examination Seating Arrangement portal. It is a Go, Gin, GORM
> and MySQL 8 API with a React, TypeScript and Tailwind frontend. The repo is at
> github.com/Pramila-N/coe-exam-seating. It has three roles: CoE administrator,
> student and invigilator. The demo database is seeded with three admins, fifteen
> students, two invigilators, four halls and three examinations.

**Do:** point out the three demo-account buttons on the login card. They fill the
email and password fields; click **Sign in** to continue.

---

### 00:30–01:15 — Admin dashboard and seeded data

**Do:** click **CoE Administrator**, then sign in as `ananya.rao@iecc.edu`.

**Show:** the Dashboard.

**Say:**

> The dashboard is scoped to the signed-in administrator. This admin owns three
> halls, two examinations and twelve live allocations. The recent audit trail is
> append-only and recorded in the same transaction as each mutation.

**Do:** open **Exam Halls** and show Hall A, Hall B and Hall C with capacities
60, 40 and 32. Open **Examinations** and show `CS301` in draft and `CS302` in
published state.

---

### 01:15–03:30 — Happy path: create, roster, allocate, assign, publish

**Do:** from **Examinations**, click **New examination** and create:

| Field | Value |
| ----- | ----- |
| Course code | `CS401` |
| Course name | `Algorithms` |
| Date | any date at least 14 days ahead |
| Start time | `09:00` |
| End time | `12:00` |

**Say:**

> New examinations start in draft. Draft is the only state where the exam
> metadata and candidate roster can change.

**Do:** on the new exam page, open the **Candidates** tab, click **Add
candidates**, select three students (for example Aarav Sharma, Diya Patel and
Rohan Verma), and click **Add 3 candidates**.

**Say:**

> Candidates are checked for same-day time clashes. Each student can appear only
> once in an examination, and the register number is unique within the exam.

**Do:** go back to **Overview** and click **Allocate seats**, then **Generate
allocations**.

**Show:** the success banner and the allocated state.

**Say:**

> Allocation is deterministic and transactional. Halls and candidates are
> locked, seats are generated row-major from each hall’s grid, and capacity and
> duplicate-seat checks run before anything is written.

**Do:** click **View chart** and show the grid. Point out the seat labels
`A-R01-S01`, `A-R01-S02`, and so on. Return to the exam page.

**Do:** open the **Invigilators** tab, assign Suresh Kumar to Hall A, then return
to **Overview**.

**Do:** click **Publish**, then **Publish examination**.

**Say:**

> Publishing re-validates every candidate, seat, hall owner and capacity. It is
> terminal: a published plan cannot be edited, cleared or cancelled. The audit
> trail now contains the allocation, assignment and publication events.

**Optional (adds ~20 seconds):** click **Audit Trail** and show the new
`exam.created`, `candidates.added`, `allocation.generated`, `invigilator.assigned`
and `exam.published` entries.

---

### 03:30–04:15 — Student view

**Do:** sign out, then click **Student** on the login page and sign in as
`aarav.sharma@student.iecc.edu`.

**Show:** **My Seat**.

**Say:**

> The student endpoint takes no user id. Identity comes from the JWT, so a
> student cannot request another student’s seat. Aarav sees the published
> `CS302` seat in Hall A, row 1, desk 2, label A-R01-S02, plus the new `CS401`
> seat.

**Do:** point out the hall, block, row, desk and seat label.

**Say:**

> Draft and cancelled examinations are not exposed here. The student also cannot
> call the admin dashboard or the staff chart API — those return 403.

---

### 04:15–05:00 — Invigilator view

**Do:** sign out, click **Invigilator**, sign in as `suresh.kumar@iecc.edu`.

**Show:** **My Assignments** and open the chart.

**Say:**

> The invigilator sees only published examinations to which they are assigned,
> and only the halls assigned to them. Suresh is assigned to Hall A, so the chart
> reports ten occupied seats for CS302 instead of the twelve an administrator
> sees across Hall A and Hall B. The API enforces this scope; it is not just a UI
> filter.

---

### 05:00–06:15 — IDOR attempt (required)

**Do:** switch to the incognito window and sign in as Admin B
(`vikram.menon@iecc.edu`).

**Show:** Admin B’s dashboard and halls. Only Hall D and `EC201` appear.

**Say:**

> Admin B is a valid administrator, but ownership is checked per object. Admin B
> sees only their own hall and exam.

**Do:** type the direct URL `http://127.0.0.1:5173/admin/exams/1` and press
Enter. The page shows “Examination could not be loaded” because exam 1 belongs to
Admin A.

**Do:** switch to the terminal and run the write attempt that returns the
explicit `403`:

```bash
AUTH_B=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"vikram.menon@iecc.edu","password":"Password@123"}' \
  | python -c "import json,sys; print(json.load(sys.stdin)['data']['token'])")

curl -s -X PUT http://localhost:8080/coe/halls/1 \
  -H "Authorization: Bearer $AUTH_B" \
  -H "Content-Type: application/json" \
  -d '{"name":"Hall A","block":"Block A","rows":6,"seats_per_row":10,"capacity":60}'
```

**PowerShell equivalent** if `python` is unavailable:

```powershell
$login = Invoke-RestMethod -Method Post -Uri http://localhost:8080/auth/login `
  -ContentType 'application/json' `
  -Body '{"email":"vikram.menon@iecc.edu","password":"Password@123"}'
$headers = @{ Authorization = "Bearer $($login.data.token)" }
try {
  Invoke-RestMethod -Method Put http://localhost:8080/coe/halls/1 `
    -Headers $headers -ContentType 'application/json' `
    -Body '{"name":"Hall A","block":"Block A","rows":6,"seats_per_row":10,"capacity":60}'
} catch {
  $_.ErrorDetails.Message
}
```

**Show the response:**

```json
{"success":false,"error":{"code":"forbidden","message":"You do not own this hall"}}
```

**Say:**

> The token is valid, but the server derives ownership from the JWT and the hall
> row. A client cannot supply an owner id. Admin A owns this hall; Admin B does
> not, so the request is forbidden. Read requests for another admin’s exam return
> 404 so the API does not reveal that the object exists.

**Optional (adds ~20 seconds) — illegal transition / double submit:**

```bash
AUTH_A=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"ananya.rao@iecc.edu","password":"Password@123"}' \
  | python -c "import json,sys; print(json.load(sys.stdin)['data']['token'])")

# Draft CS301 cannot be cleared: expected 409
curl -s -X DELETE http://localhost:8080/coe/exams/1/allocations \
  -H "Authorization: Bearer $AUTH_A"

# Duplicate assignment for CS302: expected 409
curl -s -X POST http://localhost:8080/coe/exams/2/invigilators \
  -H "Authorization: Bearer $AUTH_A" -H "Content-Type: application/json" \
  -d '{"invigilator_user_id":4,"hall_id":1}'
```

---

### 06:15–06:45 — Tests, docs and close

**Show:** the README “Testing and build results” table or terminal output.

**Say:**

> The backend is verified with Go build, vet and a real MySQL HTTP integration
> suite covering auth, roles, IDOR, hall immutability, my-seat, invigilator
> scoping, the full workflow, clash detection, cancellation and audit. The
> frontend passes TypeScript and Vite builds. The repo also contains the plain-SQL
> schema and seed, the ER diagram, security notes and the full API walkthrough in
> docs/api-demos.md.

**Show:** the GitHub repository URL.

**Say:**

> The demo accounts all use Password@123. The database can be reset with the Go
> migrate and seed commands documented in the README. Thank you.

---

## Shot checklist

- [ ] Login page with three role buttons
- [ ] Admin dashboard stats and recent audit
- [ ] Halls list and exam list
- [ ] Create `CS401`
- [ ] Add three candidates
- [ ] Allocate seats and show success
- [ ] Seat chart with row-major labels
- [ ] Assign Suresh to Hall A
- [ ] Publish and show published state
- [ ] Audit trail entries (optional)
- [ ] Student `My Seat` for Aarav
- [ ] Invigilator assignments and scoped chart
- [ ] Admin B sees only Hall D / `EC201`
- [ ] Direct URL to Admin A’s exam fails
- [ ] `curl` IDOR attempt returns `403`
- [ ] Illegal transition and duplicate assignment return `409` (optional)
- [ ] Tests/build table and repo URL

## Recovery notes

- **Port already in use:** stop the old process or change `PORT` /
  `VITE_API_BASE_URL`. Do not record with two API instances pointing at different
  databases.
- **`CS401` already exists:** reset the seed before recording, or use `CS402`.
- **Allocation fails:** the new exam needs at least one candidate and enough
  capacity in the admin’s halls. Hall A alone has 60 seats.
- **Login redirects to the wrong role:** sign out first. The frontend stores the
  session in `localStorage` under `coe.token` and `coe.user`.
- **Need a shorter video:** skip the optional audit and illegal-transition clips.
  The required happy path and IDOR attempt fit in about five minutes.
