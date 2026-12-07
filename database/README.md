# Database SQL

This folder contains the complete MySQL 8 schema and a deterministic development
seed as plain SQL, so the database can be inspected or imported without running
the Go migration commands.

| File | Contents |
| ---- | -------- |
| `schema.sql` | `DROP TABLE IF EXISTS` + `CREATE TABLE` for all seven application tables and `schema_migrations` |
| `seed.sql` | `INSERT` statements for the verified demo dataset |

The Go migrations in `backend/migrations/` remain the source of truth. The SQL
files are generated from the same verified schema and are provided for review,
manual database setup and assessment evidence.

## Import

Create an empty database and import both files in order:

```powershell
mysql -h 127.0.0.1 -P 3306 -u root -p -e "CREATE DATABASE IF NOT EXISTS coe_seating CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
cmd /c "mysql -h 127.0.0.1 -P 3306 -u root -p coe_seating < database\schema.sql"
cmd /c "mysql -h 127.0.0.1 -P 3306 -u root -p coe_seating < database\seed.sql"
```

On bash:

```bash
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS coe_seating CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
mysql -u root -p coe_seating < database/schema.sql
mysql -u root -p coe_seating < database/seed.sql
```

> `schema.sql` drops the application tables if they already exist. Use it only
> against a disposable development database.

`seed.sql` includes the bcrypt hashes for the demo password **`Password@123`**.
These are development-only credentials and must never be used in production.

## Verify

```sql
SELECT COUNT(*) FROM users;                    -- 20
SELECT COUNT(*) FROM exam_halls;               -- 4
SELECT COUNT(*) FROM examinations;             -- 3
SELECT COUNT(*) FROM exam_candidates;          -- 27
SELECT COUNT(*) FROM exam_seat_allocations;    -- 12
SELECT COUNT(*) FROM invigilator_hall_assignments; -- 2
SELECT COUNT(*) FROM audit_logs;               -- 5
```

The seeded examinations are:

| ID | Course | Status | Owner |
| -- | ------ | ------ | ----- |
| 1 | CS301 — Data Structures | draft | Admin A (Ananya Rao) |
| 2 | CS302 — Operating Systems | published | Admin A (Ananya Rao) |
| 3 | EC201 — Digital Electronics | draft | Admin B (Vikram Menon) |

The `schema_migrations` rows are included in `seed.sql`, so running
`go run ./cmd/migrate up` afterwards sees the schema as already applied.

## Recreate with Go instead

```powershell
cd backend
go run ./cmd/migrate reset
go run ./cmd/migrate up
go run ./cmd/seed
```

This is the preferred method during development because it exercises the real
migration runner and the idempotent seeder.
