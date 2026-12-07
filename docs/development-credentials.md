# Development Credentials

These accounts exist only in the local development dataset created by
`backend/seed`. **Never use them in production.**

- **Shared password for every seeded account:** `Password@123`
- bcrypt hashes are generated at seed time with `bcrypt.DefaultCost`.
- Emails are case-insensitive on input (normalised to lowercase).
- User IDs are stable when the database is seeded from empty; a reset can
  reassign IDs if the schema is recreated.

---

## Administrators (CoE)

| ID | Name | Email | Owns |
| -- | ---- | ----- | ---- |
| 1 | Dr. Ananya Rao | `ananya.rao@iecc.edu` | Halls A, B, C; exams CS301, CS302 |
| 2 | Prof. Vikram Menon | `vikram.menon@iecc.edu` | Hall D; exam EC201 |
| 3 | Dr. Meera Iyer | `meera.iyer@iecc.edu` | No seeded halls/exams |

**Recommended demo admin:** `ananya.rao@iecc.edu`.

Admin A owns the main demo data. Admin B exists to demonstrate ownership
isolation: signing in as Admin B and trying to open CS301/CS302 or Halls A/B/C
returns `404`.

---

## Invigilators

| ID | Name | Email |
| -- | ---- | ----- |
| 4 | Suresh Kumar | `suresh.kumar@iecc.edu` |
| 5 | Lakshmi Nair | `lakshmi.nair@iecc.edu` |

Assignments created by the seed:

| Invigilator | Exam | Hall |
| ----------- | ---- | ---- |
| Suresh Kumar | CS302 (published) | Hall A |
| Lakshmi Nair | CS302 (published) | Hall B |

Suresh sees only Hall A in the chart; Lakshmi sees only Hall B.

---

## Students

| ID | Name | Department | Register number | Email |
| -- | ---- | ---------- | --------------- | ----- |
| 6 | Aarav Sharma | CSE | `IECC-CSE-2023-001` | `aarav.sharma@student.iecc.edu` |
| 7 | Diya Patel | CSE | `IECC-CSE-2023-002` | `diya.patel@student.iecc.edu` |
| 8 | Rohan Verma | ECE | `IECC-ECE-2023-003` | `rohan.verma@student.iecc.edu` |
| 9 | Ishita Nair | EEE | `IECC-EEE-2023-004` | `ishita.nair@student.iecc.edu` |
| 10 | Kabir Singh | MECH | `IECC-MEC-2023-005` | `kabir.singh@student.iecc.edu` |
| 11 | Ananya Gupta | CSE | `IECC-CSE-2023-006` | `ananya.gupta@student.iecc.edu` |
| 12 | Aditya Menon | ECE | `IECC-ECE-2023-007` | `aditya.menon@student.iecc.edu` |
| 13 | Sneha Reddy | CIVIL | `IECC-CIV-2023-008` | `sneha.reddy@student.iecc.edu` |
| 14 | Arjun Das | CSE | `IECC-CSE-2023-009` | `arjun.das@student.iecc.edu` |
| 15 | Priya Krishnan | EEE | `IECC-EEE-2023-010` | `priya.krishnan@student.iecc.edu` |
| 16 | Rahul Joshi | MECH | `IECC-MEC-2023-011` | `rahul.joshi@student.iecc.edu` |
| 17 | Nisha Pillai | CSE | `IECC-CSE-2023-012` | `nisha.pillai@student.iecc.edu` |
| 18 | Vihaan Mehta | ECE | `IECC-ECE-2023-013` | `vihaan.mehta@student.iecc.edu` |
| 19 | Tara Iyer | CIVIL | `IECC-CIV-2023-014` | `tara.iyer@student.iecc.edu` |
| 20 | Dev Malhotra | CSE | `IECC-CSE-2023-015` | `dev.malhotra@student.iecc.edu` |

**Recommended demo student:** `aarav.sharma@student.iecc.edu`.

Aarav's seeded published seat:

| Exam | Course | Date (first seed) | Hall | Row | Desk | Label |
| ---- | ------ | ----------------- | ---- | --- | ---- | ----- |
| CS302 | Operating Systems | first seed + 10 days | Hall A | 1 | 2 | `A-R01-S02` |

Students 1–12 are candidates for CS302; students 1–15 are candidates for CS301.
CS301 is a draft, so it does not appear in My Seat until it is allocated and
published.

> Seat assignments depend on the seeded register-number sort order. Sneha Reddy
> (`IECC-CIV-2023-008`) sorts before the CSE register numbers, so she occupies
> `A-R01-S01` and Aarav occupies `A-R01-S02`.

---

## Seeded halls

| ID | Name | Block | Rows × seats | Capacity | Owner |
| -- | ---- | ----- | ------------ | -------- | ----- |
| 1 | Hall A | Block A | 6 × 10 | 60 | Admin A |
| 2 | Hall B | Block B | 5 × 8 | 40 | Admin A |
| 3 | Hall C | Block C | 4 × 8 | 32 | Admin A |
| 4 | Hall D | Block D | 5 × 6 | 30 | Admin B |

---

## Seeded examinations

Dates are computed relative to the day the seed first runs. The values below are
from a seed run on **7 December 2026**; a later reset will shift them.

| ID | Code | Name | Date | Time | Status | Owner | Candidates | Allocations |
| -- | ---- | ---- | ---- | ---- | ------ | ----- | ---------- | ----------- |
| 1 | CS301 | Data Structures | 2026-12-14 | 09:00–12:00 | `draft` | Admin A | 15 | 0 |
| 2 | CS302 | Operating Systems | 2026-12-17 | 09:00–12:00 | `published` | Admin A | 12 | 12 |
| 3 | EC201 | Digital Electronics | 2026-12-15 | 14:00–16:00 | `draft` | Admin B | 0 | 0 |

If the database is reset, re-read the Exams page for the current dates.

---

## Seeded audit events

The seed adds five historical examples for Admin A:

- `hall.created`
- `exam.created`
- `candidates.added`
- `allocation.generated`
- `exam.published`

Later actions add more events.

---

## Working with the accounts

### Sign in

Use the login page's demo buttons, or the API:

```bash
curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"ananya.rao@iecc.edu","password":"Password@123"}'
```

### Reset the dataset

```powershell
cd backend
go run ./cmd/migrate reset
go run ./cmd/migrate up
go run ./cmd/seed
```

This destroys local data. Do not run it while someone is using the demo.

### Change a password for local testing

There is no password-change API in this assessment. To change a password, update
`users.password_hash` with a new bcrypt hash or modify `seed.DemoPassword` and
re-run the seed. Re-running the seed also resets names, roles and statuses for
the seeded emails.

### Add a new demo user

Insert a row into `users` with a bcrypt hash, or extend the slices in
`backend/seed/seed.go`. Keep the `PasswordHash` column out of API responses;
the model already tags it `json:"-"`.

---

## Security warning

These credentials are intentionally public in the repository for demonstration.
Anyone who can reach the API can sign in with them. Before deploying:

1. Remove or disable the seeded accounts.
2. Use unique, strong passwords.
3. Do not run `cmd/seed` in production.
4. Rotate `JWT_SECRET`.
