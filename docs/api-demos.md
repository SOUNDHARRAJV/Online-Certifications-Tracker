# API demonstrations

Replace `8080` if `APP_PORT` differs. These requests assume the backend is running and connected to the initialized MySQL database.

## Register

```http
POST http://localhost:8080/api/auth/register
Content-Type: application/json
```

```json
{
  "name": "Test Student",
  "email": "student@example.com",
  "password": "SecurePassword123"
}
```

New users are assigned the `student` role. Do not send role or status fields as a way to control account permissions.

## Log in

```http
POST http://localhost:8080/api/auth/login
Content-Type: application/json
```

```json
{
  "email": "student@example.com",
  "password": "SecurePassword123"
}
```

Copy the `token` from the successful response. It is an HS256 JWT that expires after 24 hours.

## Read the current user

```http
GET http://localhost:8080/api/auth/me
Authorization: Bearer <JWT_TOKEN>
```

The API retrieves the current account from MySQL on each request. Responses contain no password or password hash. Disabled accounts are rejected even if their previously issued JWT has not expired.

## List certifications

`GET http://localhost:8080/api/certifications` is public and lists active certifications. Pagination defaults to page 1 with 20 results (maximum 100 per page).

```http
GET http://localhost:8080/api/certifications?search=cloud&category=Cloud&provider=Acme&difficulty=beginner&page=1&page_size=10&sort=name&order=asc
```

The response contains a `certifications` array and `pagination` metadata. Supported sort fields are `name` and `created_at`; difficulty is `beginner`, `intermediate`, or `advanced`. Inactive status filtering requires an admin bearer token.

## Get certification details

```http
GET http://localhost:8080/api/certifications/42
```

Inactive certifications are returned only to admins. A nonexistent or public-inaccessible inactive certification returns `404 Not Found`.

## Create a certification

Use the admin token returned by login:

```http
POST http://localhost:8080/api/certifications
Authorization: Bearer <ADMIN_JWT_TOKEN>
Content-Type: application/json
```

```json
{
  "title": "Go Fundamentals",
  "description": "Learn the Go programming language.",
  "provider": "Acme Learning",
  "category": "Programming",
  "difficulty": "beginner",
  "duration": 12.5,
  "skills": ["Go", "SQL"],
  "url": "https://example.com/certifications/go",
  "image_url": "https://example.com/images/go.png",
  "enrollment_open": 1,
  "status": 1
}
```

`description`, `title`, `provider`, `category`, `difficulty`, positive `duration`, and a non-empty `skills` array are required. The URL and image URL are optional and must be absolute HTTP(S) URLs when supplied. Status and enrollment availability are `1` for active/open and `0` for inactive/closed.

## Update a certification

Updates accept only the fields supplied in the JSON body; omitted values remain unchanged.

```http
PUT http://localhost:8080/api/certifications/42
Authorization: Bearer <ADMIN_JWT_TOKEN>
Content-Type: application/json
```

```json
{
  "description": "Updated course description.",
  "skills": ["Go", "REST APIs", "SQL"]
}
```

## Deactivate or reactivate

```http
PATCH http://localhost:8080/api/certifications/42/status
Authorization: Bearer <ADMIN_JWT_TOKEN>
Content-Type: application/json
```

```json
{
  "status": 0
}
```

`DELETE /api/certifications/42` is also admin-only and performs the same soft deactivation. Certification rows are never physically deleted by these APIs, preserving historical enrollment and progress records.

## Enroll in a certification

Use the student token. Student ownership is derived from the token; `user_id` is not accepted as an ownership value.

```http
POST http://localhost:8080/api/enrollments
Authorization: Bearer <STUDENT_JWT_TOKEN>
Content-Type: application/json
```

```json
{
  "certification_id": 42
}
```

An active and enrollment-open certification creates an `enrolled` record and returns `201 Created`. A missing or inactive/closed certification returns `404`; an existing active enrollment returns `409`.

## List my enrollments and history

```http
GET http://localhost:8080/api/enrollments/me?page=1&page_size=20
Authorization: Bearer <STUDENT_JWT_TOKEN>
```

`GET /api/enrollments/history?page=1&page_size=20` returns the student's records including cancelled, withdrawn, and verified enrollments. Responses include certification details, enrollment date, progress, status, completion status, and pagination metadata.

## Read enrollment details

```http
GET http://localhost:8080/api/enrollments/17
Authorization: Bearer <STUDENT_JWT_TOKEN>
```

Students can read only their own enrollment. Mentors can read enrollments only for students in `mentor_student_mapping`; admins can read any enrollment.

## Change enrollment status

The status endpoint is for student lifecycle actions (`in_progress`, `cancelled`, `withdrawn`). Verification decisions must use the audited verification endpoints below.

```http
PATCH http://localhost:8080/api/enrollments/17/status
Authorization: Bearer <STUDENT_JWT_TOKEN>
Content-Type: application/json
```

```json
{
  "status": "in_progress"
}
```

## Update progress

Students can only update their own enrollment. Progress cannot decrease. A 100% update changes the enrollment to `pending_completion`; it does not mark the certification as verified.

```http
POST http://localhost:8080/api/enrollments/17/progress
Authorization: Bearer <STUDENT_JWT_TOKEN>
Content-Type: application/json
```

```json
{
  "progress_percent": 65,
  "current_module": "Final assessment",
  "completed_modules": ["Introduction", "Core concepts"],
  "note": "Completed the practice exam."
}
```

Each successful update is appended to the history:

```http
GET http://localhost:8080/api/enrollments/17/progress
Authorization: Bearer <STUDENT_JWT_TOKEN>
```

Students receive only their own history. Assigned mentors and admins may also read it. Records are chronological and include progress, current/completed modules, note, author, and timestamp.

## Submit certification proof

When progress is 100%, submit either a URL or a certificate reference. This implementation does not upload files.

```http
POST http://localhost:8080/api/enrollments/17/proof
Authorization: Bearer <STUDENT_JWT_TOKEN>
Content-Type: application/json
```

```json
{
  "proof_url": "https://certificates.example.com/verify/abc123",
  "proof_reference": "CERT-2026-1234"
}
```

At least one field is required. Submission creates a pending verification request and changes the enrollment status to `submitted`.

## Review a verification

Assigned mentors see only their mapped students' pending requests; admins see all pending requests.

```http
GET http://localhost:8080/api/verifications/pending
Authorization: Bearer <MENTOR_OR_ADMIN_JWT_TOKEN>
```

Retrieve a request and its submitted proof with `GET /api/verifications/:id`. The owning student, the assigned mentor, or an admin may retrieve it.

An assigned mentor or admin can approve:

```http
POST http://localhost:8080/api/verifications/123/approve
Authorization: Bearer <MENTOR_OR_ADMIN_JWT_TOKEN>
```

Or reject with a mandatory reason:

```http
POST http://localhost:8080/api/verifications/123/reject
Authorization: Bearer <MENTOR_OR_ADMIN_JWT_TOKEN>
Content-Type: application/json
```

```json
{
  "reason": "The certificate name does not match the student's profile."
}
```

Each decision records the reviewer and timestamp with the original proof. Rejected submissions remain in the audit history, and the student may submit new proof after correction. Repeated or conflicting decisions return `409 Conflict`. Only approval sets enrollment status to `verified` and completion status to `completed`.

## Admin and mentor management (Stage 8)

Every request below requires `Authorization: Bearer <JWT_TOKEN>`. Admin endpoints return `403 Forbidden` to students and mentors; mentor endpoints return `403 Forbidden` to students and admins.

### Assign or reassign a mentor

Only active accounts with matching `mentor` and `student` roles can be assigned. Reassignment ends the previous active row and inserts a new row so the full assignment history remains available.

```http
POST http://localhost:8080/api/admin/mentor-assignments
Authorization: Bearer <ADMIN_JWT_TOKEN>
Content-Type: application/json
```

```json
{
  "mentor_id": 3,
  "student_id": 5
}
```

`GET /api/admin/mentor-assignments?page=1&page_size=20` lists active and ended assignments. `DELETE /api/admin/mentor-assignments/12` ends an active assignment; it never deletes the record. A duplicate active pair returns `409 Conflict`.

### Mentor dashboard and assigned students

```http
GET http://localhost:8080/api/mentor/dashboard
Authorization: Bearer <MENTOR_JWT_TOKEN>
```

The response includes assigned/active student counts, completed certifications, pending verifications, recent progress, and students needing attention. All statistics are calculated from current MySQL records.

```http
GET http://localhost:8080/api/mentor/students?page=1&page_size=20
Authorization: Bearer <MENTOR_JWT_TOKEN>
```

```http
GET http://localhost:8080/api/mentor/students/5
Authorization: Bearer <MENTOR_JWT_TOKEN>
```

The student detail contains safe profile fields, active enrollments and their current progress, recent progress activity, and the student's proof/review history. Request progress history using `GET /api/enrollments/:enrollment_id/progress`; review a submitted proof using the Stage 7 verification endpoints. A mentor receives `404 Not Found` for a student without an active assignment.

### Admin dashboard and user management

```http
GET http://localhost:8080/api/admin/dashboard
Authorization: Bearer <ADMIN_JWT_TOKEN>
```

The response contains total users, students, mentors, certifications, active enrollments, completed certifications, pending verification requests, and recent platform activity; counts come from MySQL queries.

```http
GET http://localhost:8080/api/admin/users?search=casey&role=student&page=1&page_size=20
Authorization: Bearer <ADMIN_JWT_TOKEN>
```

Search is case-insensitive according to the database collation. The optional role filter is `student`, `mentor`, or `admin`. User list/detail responses omit password hashes.

```http
GET http://localhost:8080/api/admin/users/5
Authorization: Bearer <ADMIN_JWT_TOKEN>
```

Activate or deactivate an account:

```http
PATCH http://localhost:8080/api/admin/users/5/status
Authorization: Bearer <ADMIN_JWT_TOKEN>
Content-Type: application/json
```

```json
{
  "status": 0
}
```

Role changes use `PATCH /api/admin/users/:id/role` with `{"role":"mentor"}`. An admin cannot deactivate themself, change their own role, remove the last active admin, or change a user's role while that user has an active mentor assignment. Deactivated users' existing tokens stop working on their next request.

### Manual role and reassignment checks

1. Log in using the seeded admin `avery.admin@example.test` and mentor `morgan.mentor@example.test` accounts in a disposable local database.
2. Assign mentor ID `3` to student ID `5`, list assignments, and verify an active assignment appears.
3. Assign a different mentor to student `5`; verify the prior row has `active:false` and an end timestamp while the new row is active. Repeating the current assignment should return `409`.
4. Log in as the mentor and load `/api/mentor/students/5`; then request a student without an assignment and verify `404`.
5. Try admin routes with a student/mentor token and mentor routes with an admin token; verify `403`.
6. Deactivate a test account, then retry with its existing token and verify `401`. Reactivate it and log in again.
7. Compare dashboard totals with SQL counts from `users`, `certifications`, `certification_enrollments`, and pending `certification_verifications`; verify counts update after changing test records.

Seed passwords are development-only and documented in the root README; use only a disposable database.
