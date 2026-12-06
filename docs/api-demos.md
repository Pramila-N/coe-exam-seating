# API Demos

Every endpoint returns the same envelope:

```json
{ "success": true, "message": "…", "data": … }
```

```json
{ "success": false, "error": { "code": "…", "message": "…" } }
```

Examples below use `curl`. On Windows PowerShell, use `curl.exe` rather than the
`curl` alias, or use the PowerShell block in section 2.

Base URL: `http://localhost:8080`.

Examples are abridged where noted, and generated IDs depend on the current
database state. Dates and counts below match the seeded demo database described
in [`development-credentials.md`](development-credentials.md) at the time of
writing.

---

## 1. Health check

```bash
curl http://localhost:8080/health
```

```json
{
  "status": "ok",
  "database": "connected",
  "time": "2026-12-06T22:39:00+05:30"
}
```

---

## 2. Log in

```bash
curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"ananya.rao@iecc.edu","password":"Password@123"}'
```

Observed response (abridged):

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9…",
    "token_type": "Bearer",
    "expires_at": "2026-12-07T10:39:00+05:30",
    "user": {
      "id": 1,
      "name": "Dr. Ananya Rao",
      "email": "ananya.rao@iecc.edu",
      "role": "coe_admin",
      "created_at": "2026-12-06T22:38:37.236+05:30"
    }
  }
}
```

### Store the token (bash)

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"ananya.rao@iecc.edu","password":"Password@123"}' \
  | python -c "import json,sys; print(json.load(sys.stdin)['data']['token'])")

AUTH="Authorization: Bearer $TOKEN"
```

### PowerShell

```powershell
$login = Invoke-RestMethod -Method Post `
  -Uri http://localhost:8080/auth/login `
  -ContentType 'application/json' `
  -Body '{"email":"ananya.rao@iecc.edu","password":"Password@123"}'
$headers = @{ Authorization = "Bearer $($login.data.token)" }
```

---

## 3. Current profile

```bash
curl -s http://localhost:8080/auth/me -H "$AUTH"
```

```json
{
  "success": true,
  "message": "Profile loaded",
  "data": {
    "id": 1,
    "name": "Dr. Ananya Rao",
    "email": "ananya.rao@iecc.edu",
    "role": "coe_admin",
    "created_at": "2026-12-06T22:38:37.236+05:30"
  }
}
```

---

## 4. Admin dashboard

```bash
curl -s http://localhost:8080/coe/dashboard -H "$AUTH"
```

Observed summary on the seeded database:

```json
{
  "success": true,
  "message": "Dashboard loaded",
  "data": {
    "stats": {
      "total_halls": 3,
      "total_capacity": 132,
      "total_exams": 2,
      "total_candidates": 27,
      "total_allocations": 12,
      "draft_exams": 1,
      "allocated_exams": 0,
      "published_exams": 1,
      "cancelled_exams": 0
    },
    "halls": [
      {
        "hall_id": 1,
        "hall_name": "Hall A",
        "block": "Block A",
        "capacity": 60,
        "occupied": 10,
        "vacant": 50,
        "utilization_percent": 16.67,
        "exam_id": 2,
        "exam_course_code": "CS302"
      },
      {
        "hall_id": 2,
        "hall_name": "Hall B",
        "block": "Block B",
        "capacity": 40,
        "occupied": 2,
        "vacant": 38,
        "utilization_percent": 5,
        "exam_id": 2,
        "exam_course_code": "CS302"
      },
      {
        "hall_id": 3,
        "hall_name": "Hall C",
        "block": "Block C",
        "capacity": 32,
        "occupied": 0,
        "vacant": 32,
        "utilization_percent": 0
      }
    ],
    "recent_audit": [
      {
        "id": 5,
        "actor_user_id": 1,
        "actor_name": "Dr. Ananya Rao",
        "actor_email": "ananya.rao@iecc.edu",
        "action": "exam.published",
        "entity_type": "examination",
        "entity_id": 2,
        "details": "{\"course_code\": \"CS302\"}",
        "created_at": "2026-12-06T02:38:37.39+05:30"
      }
    ]
  }
}
```

> The live response contains all five seeded audit entries; the snippet above is
> abridged. The dashboard is scoped to the authenticated administrator. Admin B
> sees their own hall (Hall D) and exam (EC201), not Admin A's data.

---

## 5. Halls

### List

```bash
curl -s http://localhost:8080/coe/halls -H "$AUTH"
```

Observed (first two halls):

```json
{
  "success": true,
  "message": "Halls loaded",
  "data": [
    {
      "id": 1,
      "name": "Hall A",
      "block": "Block A",
      "capacity": 60,
      "rows": 6,
      "seats_per_row": 10,
      "created_by": 1,
      "status": "1",
      "active_allocations": 10,
      "utilization_percent": 16.67
    },
    {
      "id": 2,
      "name": "Hall B",
      "block": "Block B",
      "capacity": 40,
      "rows": 5,
      "seats_per_row": 8,
      "created_by": 1,
      "status": "1",
      "active_allocations": 2,
      "utilization_percent": 5
    }
  ]
}
```

### Create

```bash
curl -s -X POST http://localhost:8080/coe/halls \
  -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"name":"Hall E","block":"Block E","rows":5,"seats_per_row":10,"capacity":50}'
```

`capacity` must equal `rows × seats_per_row`, otherwise the request is rejected.

### Update

```bash
curl -s -X PUT http://localhost:8080/coe/halls/3 \
  -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"name":"Hall C","block":"Block C","rows":4,"seats_per_row":8,"capacity":32}'
```

A hall with live allocations cannot be edited:

```json
{
  "success": false,
  "error": {
    "code": "conflict",
    "message": "Hall cannot be modified while active seat allocations reference it"
  }
}
```

### Delete

This deletes the Hall E created above (ID `5` in a freshly seeded database) and
leaves the seeded halls untouched.

```bash
curl -s -X DELETE http://localhost:8080/coe/halls/5 -H "$AUTH"
```

Soft deletion sets `status = '0'`. The hall disappears from lists, and its name
can be reused later.

---

## 6. Examinations

### Create

```bash
curl -s -X POST http://localhost:8080/coe/exams \
  -H "$AUTH" -H "Content-Type: application/json" \
  -d '{
    "course_code": "CS401",
    "course_name": "Algorithms",
    "exam_date": "2026-12-20",
    "start_time": "09:00",
    "end_time": "12:00"
  }'
```

```json
{
  "success": true,
  "message": "Examination created successfully",
  "data": {
    "id": 4,
    "course_code": "CS401",
    "course_name": "Algorithms",
    "exam_date": "2026-12-20",
    "start_time": "09:00",
    "end_time": "12:00",
    "exam_status": "draft",
    "created_by": 1,
    "status": "1"
  }
}
```

### List

```bash
curl -s "http://localhost:8080/coe/exams?search=CS" -H "$AUTH"
```

Observed on the seeded database before creating `CS401`:

```json
{
  "success": true,
  "message": "Examinations loaded",
  "data": [
    {
      "id": 2,
      "course_code": "CS302",
      "course_name": "Operating Systems",
      "exam_date": "2026-12-16",
      "start_time": "09:00",
      "end_time": "12:00",
      "exam_status": "published",
      "candidate_count": 12,
      "allocation_count": 12
    },
    {
      "id": 1,
      "course_code": "CS301",
      "course_name": "Data Structures",
      "exam_date": "2026-12-13",
      "start_time": "09:00",
      "end_time": "12:00",
      "exam_status": "draft",
      "candidate_count": 15,
      "allocation_count": 0
    }
  ]
}
```

### Add candidates

The example adds a student to the exam created above (ID `4` in a freshly
seeded database; adjust the ID if yours differs).

```bash
curl -s -X POST http://localhost:8080/coe/exams/4/candidates \
  -H "$AUTH" -H "Content-Type: application/json" \
  -d '{
    "candidates": [
      { "user_id": 6, "dept": "CSE", "register_no": "IECC-CSE-2023-001" }
    ]
  }'
```

Returns `201 Created` and the updated candidate list.

Clash example: if the same student is added to another exam on `2026-12-20`
whose time overlaps `09:00–12:00`, the request is rejected with structured
details:

```json
{
  "success": false,
  "error": {
    "code": "conflict",
    "message": "One or more candidates clash with another examination on the same date",
    "details": [
      {
        "user_id": 6,
        "student_name": "Aarav Sharma",
        "register_no": "IECC-CSE-2023-001",
        "conflicting_exam_id": 4,
        "course_code": "CS401",
        "course_name": "Algorithms",
        "start_time": "09:00",
        "end_time": "12:00"
      }
    ]
  }
}
```

### Allocate

```bash
curl -s -X POST http://localhost:8080/coe/exams/1/allocate -H "$AUTH"
```

```json
{
  "success": true,
  "message": "Allocation completed successfully",
  "data": {
    "exam_id": 1,
    "course_code": "CS301",
    "candidate_count": 15,
    "total_capacity": 132,
    "allocated_count": 15,
    "halls_used": 1,
    "occupied_seats": 15,
    "vacant_seats": 117,
    "utilization_percent": 11.36,
    "status": "allocated",
    "halls": [
      {
        "hall_id": 1,
        "hall_name": "Hall A",
        "block": "Block A",
        "capacity": 60,
        "occupied": 15,
        "vacant": 45,
        "utilization_percent": 25,
        "used": true
      },
      {
        "hall_id": 2,
        "hall_name": "Hall B",
        "block": "Block B",
        "capacity": 40,
        "occupied": 0,
        "vacant": 40,
        "utilization_percent": 0,
        "used": false
      },
      {
        "hall_id": 3,
        "hall_name": "Hall C",
        "block": "Block C",
        "capacity": 32,
        "occupied": 0,
        "vacant": 32,
        "utilization_percent": 0,
        "used": false
      }
    ]
  }
}
```

If capacity is insufficient the response is `400` with a shortage breakdown.

### Seating chart

```bash
curl -s http://localhost:8080/coe/exams/2/chart -H "$AUTH"
```

Abridged response:

```json
{
  "success": true,
  "message": "Seating chart loaded",
  "data": {
    "examination": {
      "id": 2,
      "course_code": "CS302",
      "course_name": "Operating Systems",
      "exam_date": "2026-12-16",
      "start_time": "09:00",
      "end_time": "12:00",
      "exam_status": "published"
    },
    "candidate_count": 12,
    "allocated_count": 12,
    "total_occupied": 12,
    "total_vacant": 88,
    "halls": [
      {
        "hall_id": 1,
        "hall_name": "Hall A",
        "block": "Block A",
        "capacity": 60,
        "rows": 6,
        "seats_per_row": 10,
        "occupied": 10,
        "vacant": 50,
        "utilization_percent": 16.67,
        "seats": [
          {
            "seat_label": "A-R01-S01",
            "row": 1,
            "seat": 1,
            "occupied": true,
            "allocation_id": 1,
            "register_no": "IECC-CIV-2023-008",
            "student_name": "Sneha Reddy",
            "dept": "CIVIL"
          },
          {
            "seat_label": "A-R01-S02",
            "row": 1,
            "seat": 2,
            "occupied": true,
            "allocation_id": 2,
            "register_no": "IECC-CSE-2023-001",
            "student_name": "Aarav Sharma",
            "dept": "CSE"
          }
        ]
      }
    ]
  }
}
```

The response includes every seat, including vacant ones, so the UI can render the
complete hall.

### Move a seat

This example assumes the `CS301` allocation above; use the actual allocation ID
from your database. Moving is allowed only while the exam is `allocated`.

```bash
curl -s -X PUT http://localhost:8080/coe/exams/allocations/13 \
  -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"hall_id":1,"seat_label":"A-R06-S10"}'
```

```json
{
  "success": true,
  "message": "Seat moved successfully",
  "data": {
    "allocation_id": 13,
    "examination_id": 1,
    "hall_id": 1,
    "hall_name": "Hall A",
    "seat_label": "A-R06-S10",
    "register_no": "IECC-CIV-2023-008"
  }
}
```

Moving onto an occupied seat returns `409 Conflict`. The same endpoint rejects a
seat move when the examination is already published.

### Clear allocations

```bash
curl -s -X DELETE http://localhost:8080/coe/exams/1/allocations -H "$AUTH"
```

```json
{
  "success": true,
  "message": "Allocations cleared successfully",
  "data": null
}
```

Moves an `allocated` exam back to `draft` and soft-deletes its allocations.
Published exams cannot be cleared.

### Publish

After clearing, re-run the allocate call above so the exam is `allocated`
again, then publish it:

```bash
curl -s -X POST http://localhost:8080/coe/exams/1/publish -H "$AUTH"
```

```json
{
  "success": true,
  "message": "Examination seating published successfully",
  "data": {
    "exam_id": 1,
    "candidate_count": 15,
    "allocation_count": 15,
    "status": "published",
    "message": "Examination seating published successfully"
  }
}
```

Publishing is terminal: no further allocate, move, clear or cancel operation is
accepted on this exam.

### Cancel

Cancel works only from `draft` or `allocated`. The example cancels exam `4`,
created earlier in this walkthrough while it is still a draft:

```bash
curl -s -X POST http://localhost:8080/coe/exams/4/cancel -H "$AUTH"
```

```json
{
  "success": true,
  "message": "Examination cancelled successfully",
  "data": null
}
```

If the exam was `allocated`, its allocations are soft-deleted. Published exams
cannot be cancelled and return `409 Conflict`.

---

## 7. Student: my seat

```bash
# log in as a student and use that token
STUDENT=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"aarav.sharma@student.iecc.edu","password":"Password@123"}' \
  | python -c "import json,sys; print(json.load(sys.stdin)['data']['token'])")

curl -s http://localhost:8080/coe/exams/my-seat \
  -H "Authorization: Bearer $STUDENT"
```

Observed on the freshly seeded database (before this walkthrough publishes
`CS301`):

```json
{
  "success": true,
  "message": "Published seats loaded",
  "data": [
    {
      "examination_id": 2,
      "course_code": "CS302",
      "course_name": "Operating Systems",
      "exam_date": "2026-12-16",
      "start_time": "09:00",
      "end_time": "12:00",
      "hall_name": "Hall A",
      "block": "Block A",
      "row": 1,
      "desk": 2,
      "seat_label": "A-R01-S02"
    }
  ]
}
```

There is no `user_id` parameter. Identity is taken from the JWT only. If the
student has no published seat, the endpoint returns `404` with a friendly
message.

If you followed the publish step above, this student now also has a `CS301` seat.
Results are ordered by exam date, so `CS301` appears first with
`"seat_label": "A-R01-S03"`, followed by the `CS302` entry shown above.

---

## 8. Invigilator

### My assignments

```bash
INVIGILATOR=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"suresh.kumar@iecc.edu","password":"Password@123"}' \
  | python -c "import json,sys; print(json.load(sys.stdin)['data']['token'])")

curl -s http://localhost:8080/coe/invigilator/assignments \
  -H "Authorization: Bearer $INVIGILATOR"
```

Observed:

```json
{
  "success": true,
  "message": "Assignments loaded",
  "data": [
    {
      "id": 1,
      "examination_id": 2,
      "hall_id": 1,
      "invigilator_user_id": 4,
      "course_code": "CS302",
      "course_name": "Operating Systems",
      "exam_date": "2026-12-16",
      "start_time": "09:00",
      "end_time": "12:00",
      "exam_status": "published",
      "hall_name": "Hall A",
      "block": "Block A",
      "invigilator_name": "Suresh Kumar",
      "invigilator_email": "suresh.kumar@iecc.edu"
    }
  ]
}
```

### Scoped chart

```bash
curl -s http://localhost:8080/coe/exams/2/chart \
  -H "Authorization: Bearer $INVIGILATOR"
```

Observed summary:

```json
{
  "success": true,
  "message": "Seating chart loaded",
  "data": {
    "examination": { "id": 2, "course_code": "CS302", "exam_status": "published" },
    "candidate_count": 12,
    "allocated_count": 10,
    "total_occupied": 10,
    "total_vacant": 50,
    "halls": [
      {
        "hall_id": 1,
        "hall_name": "Hall A",
        "capacity": 60,
        "occupied": 10,
        "vacant": 50
      }
    ]
  }
}
```

The same exam chart for an administrator reports `allocated_count: 12` and both
Hall A (10) and Hall B (2), because administrators see all halls. Invigilator
counts are deliberately scoped to the halls they can see.

Requesting a published exam to which the invigilator is not assigned returns
`403`. Requesting a draft/published exam as a student returns `403`.

---

## 9. Admin: assign an invigilator

This example uses the published `CS301` exam (ID `1`). The seed already assigns
Suresh Kumar to Hall A and Lakshmi Nair to Hall B for `CS302`; repeating one of
those exact assignments returns `409`. `CS301` has live allocations in Hall A, so
an invigilator can be assigned there even though the exam is published.

```bash
curl -s -X POST http://localhost:8080/coe/exams/1/invigilators \
  -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"invigilator_user_id":4,"hall_id":1}'
```

```json
{
  "success": true,
  "message": "Invigilator assigned successfully",
  "data": {
    "id": 3,
    "examination_id": 1,
    "hall_id": 1,
    "invigilator_user_id": 4,
    "status": "1"
  }
}
```

Remove:

```bash
curl -s -X DELETE http://localhost:8080/coe/exams/1/invigilators/3 -H "$AUTH"
```

---

## 10. Audit log

```bash
curl -s "http://localhost:8080/coe/audit-logs?limit=10" -H "$AUTH"
```

```json
{
  "success": true,
  "message": "Audit logs loaded",
  "data": [
    {
      "id": 5,
      "actor_user_id": 1,
      "actor_name": "Dr. Ananya Rao",
      "actor_email": "ananya.rao@iecc.edu",
      "action": "exam.published",
      "entity_type": "examination",
      "entity_id": 2,
      "details": "{\"course_code\": \"CS302\"}",
      "created_at": "2026-12-06T02:38:37.39+05:30"
    }
  ]
}
```

`details` is returned as a JSON-encoded string, not a nested object. The UI
parses and pretty-prints it. Audit entries are owner-scoped and append-only.

---

## 11. Error examples

### Missing token → `401`

```bash
curl -s http://localhost:8080/coe/dashboard
```

```json
{
  "success": false,
  "error": { "code": "unauthorized", "message": "Authentication required" }
}
```

### Wrong role → `403`

```bash
curl -s http://localhost:8080/coe/dashboard \
  -H "Authorization: Bearer $STUDENT"
```

```json
{
  "success": false,
  "error": {
    "code": "forbidden",
    "message": "You do not have permission to perform this action"
  }
}
```

### Another administrator's object → `404`

```json
{
  "success": false,
  "error": { "code": "not_found", "message": "Examination not found" }
}
```

### Invalid transition → `409`

```json
{
  "success": false,
  "error": {
    "code": "conflict",
    "message": "Only an allocated examination can be published",
    "details": { "exam_status": "draft" }
  }
}
```

### Invalid payload → `400`

```json
{
  "success": false,
  "error": {
    "code": "bad_request",
    "message": "Request body contains unknown fields"
  }
}
```

---

## 12. Status code summary

| Code | When |
| ---- | ---- |
| `200` | Successful read or mutation |
| `201` | Resource created (hall, exam, candidates) |
| `204` | CORS preflight |
| `400` | Invalid JSON, unknown fields, validation failure, insufficient capacity |
| `401` | Missing/invalid/expired token, inactive account |
| `403` | Wrong role, not assigned, not owner for a write |
| `404` | Missing object, or object owned by another administrator |
| `409` | Workflow conflict, seat occupied, candidate clash, duplicate, live allocation blocks hall edit |
| `503` | Health check cannot reach the database |
