# Security Design

This document describes the security controls in the application, the threats
they address, and the known limitations for a production deployment.

---

## 1. Assets and trust boundaries

| Asset | Why it matters |
| ----- | -------------- |
| Password hashes | Credential compromise |
| Student personal data | Names, emails, departments, register numbers, seat assignments |
| Examination plan | Integrity of published seating |
| Hall and exam ownership | Administrator isolation |
| Audit trail | Non-repudiation and incident investigation |
| JWT secret | Full authentication bypass if leaked |

Trust boundaries:

```
Browser (untrusted input)
   │
   ▼
HTTP API (validates and authorises)
   │
   ▼
MySQL (enforces structural constraints)
```

The client is never trusted for identity, role, ownership or workflow state.

---

## 2. Authentication

### Password storage

- Passwords are hashed with **bcrypt** using `bcrypt.DefaultCost` (cost 10).
- Plaintext passwords are never stored, logged or returned.
- `User.PasswordHash` is tagged `json:"-"`, so even accidental serialisation
  cannot expose the hash.
- Seeded demo accounts share a documented development password; this is
  intentional for the assessment and must not be used in production.

### JWT

- Signed with **HS256**.
- Claims: `uid`, `role`, `iss`, `sub`, `iat`, `nbf`, `exp`.
- Lifetime is configurable (`JWT_EXPIRY_HOURS`, default 12, maximum 168).
- Parsing enforces:
  - the exact HS256 algorithm (`WithValidMethods`);
  - the expected issuer (`coe-seating-api`);
  - the presence of an expiry (`WithExpirationRequired`);
  - a non-zero user ID.
- `JWT_SECRET` must be at least 32 characters and is never hard-coded.

### Why middleware reloads the user

A JWT is a snapshot. If an account is deactivated or soft-deleted, an old token
would remain valid until expiry if the API trusted claims alone. The `Auth`
middleware therefore loads the user by ID from MySQL on every request and
rejects the request if the account is missing or inactive. The role is also read
from the database, so a stale token cannot retain an old role.

All authentication failures return the same `401` shape and do not reveal
whether the token was missing, malformed, expired or belonged to a disabled
account.

### Session storage trade-off

The frontend stores the token and public profile in `localStorage`
(`coe.token`, `coe.user`). This is simple and works across tabs, but it is
readable by any script running in the origin. For production, prefer:

- short-lived access tokens in memory;
- refresh tokens in `HttpOnly`, `Secure`, `SameSite` cookies;
- CSRF protection if cookies are used;
- a strict Content Security Policy.

---

## 3. Authorization

### Role matrix

| Capability | Admin | Student | Invigilator |
| ---------- | :---: | :-----: | :---------: |
| Login / `auth/me` | ✅ | ✅ | ✅ |
| Dashboard, audit logs | ✅ | ❌ | ❌ |
| Student / invigilator directory | ✅ | ❌ | ❌ |
| Create/edit/delete halls | ✅ | ❌ | ❌ |
| Create/edit/delete exams | ✅ | ❌ | ❌ |
| Add candidates | ✅ | ❌ | ❌ |
| Allocate / move / clear / publish | ✅ | ❌ | ❌ |
| Assign invigilators | ✅ | ❌ | ❌ |
| View full staff chart | ✅ | ❌ | own halls only |
| View own published seat | ❌ | ✅ | ❌ |
| View own invigilator assignments | ❌ | ❌ | ✅ |

Role gates are enforced twice:

1. `middleware.RequireRole` rejects the wrong role with `403`.
2. Every service method calls `requireRole` again, so a route accidentally
   registered without the gate still cannot perform the action.

### Object-level authorization (IDOR)

Role checks are not enough: two administrators must not read or modify each
other's data.

- Hall queries use `created_by = actor.id`.
- Exam queries use `created_by = actor.id`.
- Writes re-check `exam.CreatedBy == actor.ID` and
  `hall.CreatedBy == actor.ID`.
- A student's identity comes exclusively from the JWT; no `user_id` is accepted
  from the request body or query string.
- An invigilator's chart access requires an active assignment to the requested
  examination and is further restricted to the assigned halls.

When an object exists but belongs to another administrator, the API returns
**`404 Not Found`**, not `403`. This avoids confirming the existence of another
tenant's records.

### Admin visibility of invigilators

Invigilator assignment is per examination. The service verifies:

- the exam belongs to the caller;
- the hall belongs to the caller;
- the target user is an active invigilator;
- the assignment does not already exist.

---

## 4. Input validation

- All request bodies use typed structs with Gin binding.
- `binding.EnableDecoderDisallowUnknownFields` rejects unknown JSON properties,
  preventing clients from smuggling fields such as `user_id`, `status`,
  `exam_status` or `created_by`.
- IDs must be positive integers; invalid IDs return `400`.
- Emails are normalised and validated.
- Course codes are uppercased and restricted to 2–20 letters, digits or hyphens.
- Register numbers are uppercased, length-limited and character-restricted.
- Dates must be `YYYY-MM-DD`; times must be `HH:MM` with `end > start`.
- Exam dates cannot be in the past when creating or rescheduling.
- Bulk candidate requests are limited to 500 entries.
- Hall names/blocks and course names have explicit length limits.
- Invalid filters (status/date) return `400` rather than silently returning all
  rows.
- Seat moves validate the destination label against the hall's real layout.
- Allocation rejects insufficient capacity with a shortage breakdown.

### SQL injection

All queries use GORM parameter binding or `?` placeholders. The only dynamic SQL
identifier is the database name in `cmd/migrate create`, which is taken from
trusted configuration and has backticks escaped defensively.

---

## 5. Business-rule protections

| Risk | Control |
| ---- | ------- |
| Over-capacity allocation | Capacity check before insert; publication re-check |
| Duplicate student or seat | Database partial unique indexes + service checks |
| Overlapping exams for a student | Same-day half-open interval clash detection |
| Editing a live plan | Exam edits only in `draft`; hall edits blocked with live allocations |
| Deleting an active plan | Delete only allowed for `draft`/`cancelled` |
| Re-publishing or re-cancelling | `published` is terminal; status transitions checked under row lock |
| Concurrent mutations | Transactions + `SELECT ... FOR UPDATE` |
| Cross-owner references | Exam/hall ownership re-checked on every write |
| Invalid seat labels | Validated against row/seat bounds and hall prefix |

---

## 6. Error handling

`handlers.respondError` is the only error boundary:

- Known `AppError` values expose a safe message, a stable code and optional
  structured details.
- Unknown errors are logged server-side and returned as a generic
  `500 Internal Server Error`.
- Raw SQL errors, stack traces and connection strings are never returned.
- Login returns the same message for an unknown email and a wrong password.

---

## 7. Audit trail

- Every mutation records actor, action, entity, entity ID, structured details
  and timestamp.
- Audit insert participates in the same transaction as the mutation: if the
  audit insert fails, the mutation rolls back.
- Audit reads are scoped to the actor's own entries.
- No update or delete API exists for audit rows.
- `details` is stored as MySQL `JSON` for queryability and returned as a
  JSON-encoded string; the UI pretty-prints it.

---

## 8. Transport and deployment

Current development defaults:

- CORS allow-list: `http://localhost:5173`, `http://127.0.0.1:5173`.
- Credentials are not used because the JWT travels in the `Authorization`
  header.
- HTTP server timeouts: 10 s header read, 30 s read/write, 90 s idle.

Production checklist:

1. Serve only over HTTPS; redirect HTTP.
2. Set a unique, random `JWT_SECRET` via a secret manager.
3. Restrict `CORS_ORIGINS` to the exact production frontend origin.
4. Use a dedicated MySQL user with least privilege.
5. Add rate limiting on `/auth/login` and write endpoints.
6. Add security headers (HSTS, CSP, `X-Content-Type-Options`,
   `X-Frame-Options`, `Referrer-Policy`).
7. Centralise logs and alert on repeated `401`/`403`/`409` responses.
8. Disable Gin debug output and SQL logging in production.
9. Back up the database and test restore procedures.
10. Never run the seed command against production.

---

## 9. Known limitations

| Limitation | Impact | Recommended fix |
| ---------- | ------ | --------------- |
| Token in `localStorage` | XSS can steal the session | HttpOnly cookie + refresh rotation |
| No refresh/revocation list | Logout only clears the client token | Server-side session/version column |
| No login rate limiting | Brute-force attempts are possible | IP + account throttling, lockout |
| No password change/reset flow | Out of assessment scope | Email reset with single-use tokens |
| Shared demo password | Fine for local demo only | Unique credentials, forced rotation |
| CORS is configuration-based | Misconfiguration can widen access | Environment-specific allow-lists and tests |
| No field-level encryption | DB administrators can read data | Encryption at rest / column encryption |
| Audit log has no hash chain | A DB administrator could alter history | Append-only storage or signed batches |

None of these limitations affect the correctness of the assessment features, but
they should be addressed before any real student data is processed.
