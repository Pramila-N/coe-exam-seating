# Database Design

The schema is defined by seven explicit SQL migrations in
`backend/migrations/`. GORM `AutoMigrate` is intentionally **not** used: the
database structure is part of the reviewed source of truth.

---

## 1. Entity–relationship diagram

```mermaid
erDiagram
    users ||--o{ exam_halls : "creates (created_by)"
    users ||--o{ examinations : "creates (created_by)"
    users ||--o{ exam_candidates : "is candidate (user_id)"
    users ||--o{ exam_seat_allocations : "sits (user_id)"
    users ||--o{ invigilator_hall_assignments : "invigilates (invigilator_user_id)"
    users ||--o{ audit_logs : "acts (actor_user_id)"

    examinations ||--o{ exam_candidates : "has (examination_id)"
    examinations ||--o{ exam_seat_allocations : "contains (examination_id)"
    examinations ||--o{ invigilator_hall_assignments : "schedules (examination_id)"

    exam_halls ||--o{ exam_seat_allocations : "hosts (hall_id)"
    exam_halls ||--o{ invigilator_hall_assignments : "staffed by (hall_id)"
```

### Cardinality summary

| Relationship | Cardinality | Meaning |
| ------------ | ----------- | ------- |
| `users → exam_halls` | one-to-many | An administrator owns zero or more halls |
| `users → examinations` | one-to-many | An administrator owns zero or more examinations |
| `examinations → exam_candidates` | one-to-many | An exam has many candidate records |
| `users → exam_candidates` | one-to-many | A student can appear in many exams |
| `examinations → exam_seat_allocations` | one-to-many | An exam has one allocation per candidate when allocated |
| `exam_halls → exam_seat_allocations` | one-to-many | A hall hosts seats across many exams |
| `examinations → invigilator_hall_assignments` | one-to-many | An exam has invigilators per hall |
| `users → invigilator_hall_assignments` | one-to-many | An invigilator can be assigned to many exams |
| `users → audit_logs` | one-to-many | Every mutation is attributed to one actor |

---

## 2. Migration files

| Version | Table | Notes |
| ------- | ----- | ----- |
| `0001_users` | `users` | Roles, bcrypt hash, status |
| `0002_exam_halls` | `exam_halls` | Layout, ownership, partial name uniqueness |
| `0003_examinations` | `examinations` | Schedule, workflow status, ownership |
| `0004_exam_candidates` | `exam_candidates` | Student–exam link, register number |
| `0005_exam_seat_allocations` | `exam_seat_allocations` | Seat assignment, partial uniqueness |
| `0006_invigilator_hall_assignments` | `invigilator_hall_assignments` | Invigilator–hall–exam link |
| `0007_audit_logs` | `audit_logs` | Append-only JSON audit trail |

Each `NNNN_name.up.sql` has a matching `.down.sql`. The runner records applied
versions in `schema_migrations` and applies files in lexical order.

---

## 3. Data dictionary

### 3.1 `users`

| Column | Type | Constraints / notes |
| ------ | ---- | ------------------- |
| `id` | `BIGINT UNSIGNED` | PK, auto-increment |
| `name` | `VARCHAR(120)` | Required |
| `email` | `VARCHAR(190)` | Required, globally unique (`uq_users_email`) |
| `password_hash` | `VARCHAR(100)` | bcrypt hash, never serialised to JSON |
| `role` | `ENUM('coe_admin','student','invigilator')` | `CHECK` constraint mirrors the enum |
| `status` | `CHAR(1)` | `'1'` active, `'0'` soft-deleted; `CHECK` |
| `created_at` | `DATETIME(3)` | Default `CURRENT_TIMESTAMP(3)` |
| `updated_at` | `DATETIME(3)` | Auto-updated on change |

Indexes: `idx_users_role_status (role, status)`.

### 3.2 `exam_halls`

| Column | Type | Constraints / notes |
| ------ | ---- | ------------------- |
| `id` | `BIGINT UNSIGNED` | PK |
| `name` | `VARCHAR(120)` | Required |
| `block` | `VARCHAR(120)` | Required |
| `capacity` | `INT UNSIGNED` | `> 0` |
| `rows` | `INT UNSIGNED` | `> 0` |
| `seats_per_row` | `INT UNSIGNED` | `> 0` |
| `created_by` | `BIGINT UNSIGNED` | FK → `users.id`, owner |
| `status` | `CHAR(1)` | Soft delete |
| `created_at`, `updated_at` | `DATETIME(3)` | Timestamps |
| `active_owner_id` | generated stored | `created_by` when active, else `NULL` |
| `active_name` | generated stored | `name` when active, else `NULL` |

Constraints:

- `uq_halls_active_owner_name (active_owner_id, active_name)` — an owner cannot
  have two active halls with the same name, but a deleted name can be reused.
- `chk_halls_layout` — `capacity = rows * seats_per_row`.
- `chk_halls_capacity`, `chk_halls_rows`, `chk_halls_seats_per_row` — positive.
- FK on `created_by` → `users.id` with `ON DELETE RESTRICT`.

### 3.3 `examinations`

| Column | Type | Constraints / notes |
| ------ | ---- | ------------------- |
| `id` | `BIGINT UNSIGNED` | PK |
| `course_code` | `VARCHAR(20)` | Normalised uppercase, 2–20 chars in service validation |
| `course_name` | `VARCHAR(200)` | Required |
| `exam_date` | `DATE` | No timezone component |
| `start_time` | `TIME` | `HH:MM` in the API |
| `end_time` | `TIME` | Must be later than `start_time` |
| `exam_status` | `ENUM('draft','allocated','published','cancelled')` | Default `draft` |
| `created_by` | `BIGINT UNSIGNED` | FK → `users.id`, owner |
| `status` | `CHAR(1)` | Soft delete |
| `created_at`, `updated_at` | `DATETIME(3)` | Timestamps |

Constraints:

- `chk_exams_time_order` — `end_time > start_time`.
- `chk_exams_workflow` — status is one of the four values.
- Indexes on `(created_by, status)`, `exam_date`, `(exam_status, status)`.

### 3.4 `exam_candidates`

| Column | Type | Constraints / notes |
| ------ | ---- | ------------------- |
| `id` | `BIGINT UNSIGNED` | PK |
| `examination_id` | `BIGINT UNSIGNED` | FK → `examinations.id` |
| `user_id` | `BIGINT UNSIGNED` | FK → `users.id` |
| `dept` | `VARCHAR(120)` | Required |
| `register_no` | `VARCHAR(64)` | Normalised uppercase |
| `status` | `CHAR(1)` | Soft delete |
| `active_exam_id` | generated stored | `examination_id` when active |
| `active_user_id` | generated stored | `user_id` when active |
| `active_register` | generated stored | `register_no` when active |

Partial unique indexes:

- `uq_candidates_active_student (active_exam_id, active_user_id)`
- `uq_candidates_active_register (active_exam_id, active_register)`

A student can be added to an exam only once, and a register number is unique
within an exam. Soft-deleted rows are excluded.

### 3.5 `exam_seat_allocations`

| Column | Type | Constraints / notes |
| ------ | ---- | ------------------- |
| `id` | `BIGINT UNSIGNED` | PK |
| `examination_id` | `BIGINT UNSIGNED` | FK → `examinations.id` |
| `user_id` | `BIGINT UNSIGNED` | FK → `users.id` |
| `hall_id` | `BIGINT UNSIGNED` | FK → `exam_halls.id` |
| `seat_label` | `VARCHAR(32)` | Example `A-R01-S03` |
| `status` | `CHAR(1)` | Soft delete |
| `active_exam_id`, `active_user_id`, `active_hall_id`, `active_seat` | generated stored | Active-row projections |

Partial unique indexes:

- `uq_alloc_active_student (active_exam_id, active_user_id)` — one seat per
  student per exam.
- `uq_alloc_active_seat (active_exam_id, active_hall_id, active_seat)` — one
  student per seat per exam/hall.

Indexes on `(examination_id, status)`, `(hall_id, status)` and
`(user_id, status)` support chart, publication and My Seat queries.

### 3.6 `invigilator_hall_assignments`

| Column | Type | Constraints / notes |
| ------ | ---- | ------------------- |
| `id` | `BIGINT UNSIGNED` | PK |
| `examination_id` | `BIGINT UNSIGNED` | FK → `examinations.id` |
| `hall_id` | `BIGINT UNSIGNED` | FK → `exam_halls.id` |
| `invigilator_user_id` | `BIGINT UNSIGNED` | FK → `users.id` |
| `status` | `CHAR(1)` | Soft delete |
| `active_exam_id`, `active_hall_id`, `active_invigilator` | generated stored | Active-row projections |

Unique index `uq_assignment_active (active_exam_id, active_hall_id,
active_invigilator)` prevents duplicate active assignments.

### 3.7 `audit_logs`

| Column | Type | Constraints / notes |
| ------ | ---- | ------------------- |
| `id` | `BIGINT UNSIGNED` | PK |
| `actor_user_id` | `BIGINT UNSIGNED` | FK → `users.id` |
| `action` | `VARCHAR(80)` | Example `exam.published` |
| `entity_type` | `VARCHAR(40)` | Example `examination` |
| `entity_id` | `BIGINT UNSIGNED` | ID of the affected row |
| `details` | `JSON` | Structured context |
| `created_at` | `DATETIME(3)` | Default current timestamp |

Indexes on `(actor_user_id, created_at)`, `(entity_type, entity_id)` and
`created_at`. There is no update or delete endpoint.

---

## 4. Why generated columns?

MySQL does not support PostgreSQL-style partial indexes such as
`UNIQUE ... WHERE status = '1'`. To enforce uniqueness only for active rows, the
schema defines stored generated columns that become `NULL` when a row is
soft-deleted. MySQL unique indexes allow multiple `NULL` values, so:

- an active hall name is unique per owner;
- deleted halls do not block name reuse;
- a student can be re-added after a candidate row is soft-deleted;
- a seat becomes available immediately when its allocation is soft-deleted;
- a removed invigilator can be assigned again.

This keeps soft deletion correct without resorting to hard deletes or
application-only checks.

### Foreign keys use `ON UPDATE RESTRICT`

Columns such as `created_by` and `examination_id` are referenced by stored
generated columns. MySQL rejects `ON UPDATE CASCADE` on such columns
(error 3104), so all foreign keys use `ON UPDATE RESTRICT`. Primary keys are
never changed by the application, so this has no practical effect. `ON DELETE
RESTRICT` protects history; the application implements deletion through status
flags.

---

## 5. Index strategy

| Query pattern | Supporting index |
| ------------- | ---------------- |
| Login by email | `uq_users_email` |
| List halls by owner | `idx_halls_owner_status` |
| List exams by owner / filter | `idx_exams_owner_status`, `idx_exams_date`, `idx_exams_workflow` |
| Candidates of an exam | `idx_candidates_exam_status`, unique active indexes |
| Chart / allocation by exam | `idx_alloc_exam_status` |
| Hall occupancy | `idx_alloc_hall_status` |
| My Seat by student | `idx_alloc_user_status` |
| Invigilator assignments | `idx_assign_invigilator_status`, `idx_assign_exam_status` |
| Audit by actor, entity, time | `idx_audit_actor_created`, `idx_audit_entity`, `idx_audit_created` |

---

## 6. Seeded development data

After `go run ./cmd/seed`:

| Entity | Count |
| ------ | ----- |
| Administrators | 3 |
| Invigilators | 2 |
| Students | 15 |
| Halls | 4 (3 owned by Admin A, 1 by Admin B) |
| Examinations | 3 |
| Candidate records | 27 (15 for CS301, 12 for CS302) |
| Published seat allocations | 12 (10 in Hall A, 2 in Hall B) |
| Invigilator assignments | 2 |
| Audit samples | 5 |

Seed dates are relative to the day the seed first runs. If the database is reset
later, the dates move forward accordingly. The seed is idempotent: users are
upserted by email, and other rows are matched by natural development keys.

---

## 7. Integrity rules at a glance

| Rule | Enforced by |
| ---- | ----------- |
| Unique email | Database |
| Hall capacity equals layout | Database `CHECK` |
| End time after start time | Database `CHECK` + service |
| One hall name per owner among active halls | Database partial unique index |
| One candidate per student per exam | Database partial unique index |
| One register number per exam | Database partial unique index |
| One seat per student per exam | Database partial unique index |
| One student per seat per exam/hall | Database partial unique index |
| Owner-only access | Services |
| Valid workflow transitions | Services |
| Candidate clash detection | Services |
| Enough capacity before allocation | Services |
| Publication completeness | Services |
| Referential integrity | Foreign keys `RESTRICT` |
