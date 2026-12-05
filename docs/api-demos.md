# API Demonstrations (IECC Specification)

These three executable demonstrations run against a freshly initialized and seeded MySQL database (`database/schema.sql` + `database/seed.sql`) with the Go backend listening on `http://localhost:8080`.

Seed credentials used below (all local seed accounts use password `password`):

| User ID | Email | Role | Mentor Mapping |
| --- | --- | --- | --- |
| `1` | `avery.admin@example.test` | `admin` | — |
| `3` | `morgan.mentor@example.test` | `mentor` | Assigned to students `5` and `6` |
| `4` | `riley.mentor@example.test` | `mentor` | Assigned to student `7` |
| `5` | `casey.student@example.test` | `student` | Mentor `3` |
| `6` | `taylor.student@example.test` | `student` | Mentor `3` |
| `7` | `quinn.student@example.test` | `student` | Mentor `4` |

Seeded enrollment IDs on a fresh database:

- Enrollment `1`: Student `5` (Casey), Certification `1`, `35%`, `in_progress`
- Enrollment `2`: Student `5` (Casey), Certification `3`, `100%`, `submitted`
- Enrollment `3`: Student `6` (Taylor), Certification `2`, `100%`, `verified`
- Enrollment `4`: Student `6` (Taylor), Certification `4`, `60%`, `in_progress`
- Enrollment `5`: Student `7` (Quinn), Certification `5`, `0%`, `enrolled`
- Enrollment `6`: Student `7` (Quinn), Certification `6`, `100%`, `rejected`

---

## Scenario 1: Happy Path (Create → Open → Enroll → Progress → Submit → Verify)

### 1. Admin login

```powershell
$adminLogin = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/auth/login" `
  -ContentType "application/json" `
  -Body '{"email":"avery.admin@example.test","password":"password"}'
$ADMIN_TOKEN = $adminLogin.token
```

Expected response (`200 OK`):

```json
{
  "message": "Login successful",
  "token": "<ADMIN_JWT>",
  "user": { "id": 1, "name": "Avery Admin", "email": "avery.admin@example.test", "role": "admin" }
}
```

### 2. Admin creates a certification (initially closed)

```powershell
$createdCert = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/certs" `
  -Headers @{ Authorization = "Bearer $ADMIN_TOKEN" } `
  -ContentType "application/json" `
  -Body '{
    "title": "Go Cloud Security Specialist",
    "description": "Hands-on certification covering secure Go services and SQL hardening.",
    "provider": "IECC Academy",
    "category": "Security",
    "difficulty": "intermediate",
    "duration": 25,
    "skills": ["Go", "MySQL", "JWT"],
    "enrollment_open": 0,
    "status": 1
  }'
```

Expected response (`201 Created`, `certification.id = 10` on fresh seed):

```json
{
  "certification": {
    "id": 10,
    "title": "Go Cloud Security Specialist",
    "enrollment_open": 0,
    "status": 1
  }
}
```

### 3. Admin opens enrollment

```powershell
Invoke-RestMethod -Method Put -Uri "http://localhost:8080/api/certs/10" `
  -Headers @{ Authorization = "Bearer $ADMIN_TOKEN" } `
  -ContentType "application/json" `
  -Body '{"enrollment_open": 1}'
```

Expected response (`200 OK`): `certification.enrollment_open` is now `1`.

### 4. Student login

```powershell
$studentLogin = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/auth/login" `
  -ContentType "application/json" `
  -Body '{"email":"casey.student@example.test","password":"password"}'
$STUDENT_TOKEN = $studentLogin.token
```

Expected response (`200 OK`): returns JWT for Casey (`id: 5`).

### 5. Student enrolls

```powershell
$enrollment = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/certs/10/enroll" `
  -Headers @{ Authorization = "Bearer $STUDENT_TOKEN" } `
  -ContentType "application/json" `
  -Body '{}'
```

Expected response (`201 Created`, `enrollment.id = 7` on fresh seed):

```json
{
  "enrollment": {
    "id": 7,
    "student_id": 5,
    "progress_percent": 0,
    "status": "enrolled",
    "completion_status": "pending",
    "active": true
  }
}
```

### 6. Student updates progress to 20%

```powershell
Invoke-RestMethod -Method Put -Uri "http://localhost:8080/api/certs/enrollments/7/progress" `
  -Headers @{ Authorization = "Bearer $STUDENT_TOKEN" } `
  -ContentType "application/json" `
  -Body '{
    "progress_percent": 20,
    "current_module": "Module 1: Threat Modeling",
    "completed_modules": ["Module 1: Threat Modeling"],
    "note": "Completed threat modeling labs."
  }'
```

Expected response (`201 Created`): `progress.progress_percent = 20`, `progress.enrollment_status = "in_progress"`.

### 7. Student updates progress to 55%

```powershell
Invoke-RestMethod -Method Put -Uri "http://localhost:8080/api/certs/enrollments/7/progress" `
  -Headers @{ Authorization = "Bearer $STUDENT_TOKEN" } `
  -ContentType "application/json" `
  -Body '{
    "progress_percent": 55,
    "current_module": "Module 2: SQL Injection Defense",
    "completed_modules": ["Module 1: Threat Modeling", "Module 2: SQL Injection Defense"],
    "note": "Finished parameterized SQL exercises."
  }'
```

Expected response (`201 Created`): `progress.progress_percent = 55`, `progress.enrollment_status = "in_progress"`.

### 8. Student updates progress to 100%

```powershell
Invoke-RestMethod -Method Put -Uri "http://localhost:8080/api/certs/enrollments/7/progress" `
  -Headers @{ Authorization = "Bearer $STUDENT_TOKEN" } `
  -ContentType "application/json" `
  -Body '{
    "progress_percent": 100,
    "current_module": "Capstone Assessment",
    "completed_modules": ["Module 1: Threat Modeling", "Module 2: SQL Injection Defense", "Capstone Assessment"],
    "note": "Passed final capstone assessment."
  }'
```

Expected response (`201 Created`): `progress.progress_percent = 100`, `progress.enrollment_status = "in_progress"` (remains `in_progress` until proof is submitted).

### 9. Student submits proof

```powershell
Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/certs/enrollments/7/submit" `
  -Headers @{ Authorization = "Bearer $STUDENT_TOKEN" } `
  -ContentType "application/json" `
  -Body '{
    "proof_url": "https://certificates.example.test/verify/casey-go-sec-2026",
    "proof_reference": "IECC-GO-2026-007"
  }'
```

Expected response (`201 Created`): creates pending verification record (`status: "pending"`) and updates enrollment to `submitted`.

### 10. Mentor login

```powershell
$mentorLogin = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/auth/login" `
  -ContentType "application/json" `
  -Body '{"email":"morgan.mentor@example.test","password":"password"}'
$MENTOR_TOKEN = $mentorLogin.token
```

Expected response (`200 OK`): returns JWT for Morgan Mentor (`id: 3`, assigned to Casey `id: 5`).

### 11. Mentor views pending verification

```powershell
Invoke-RestMethod -Method Get -Uri "http://localhost:8080/api/certs/enrollments/pending" `
  -Headers @{ Authorization = "Bearer $MENTOR_TOKEN" }
```

Expected response (`200 OK`): includes pending verification for `enrollment_id: 7` (`student_id: 5`).

### 12. Mentor reviews progress history

```powershell
Invoke-RestMethod -Method Get -Uri "http://localhost:8080/api/certs/enrollments/7/logs" `
  -Headers @{ Authorization = "Bearer $MENTOR_TOKEN" }
```

Expected response (`200 OK`): chronological array with `20%`, `55%`, and `100%` records.

### 13. Mentor approves

```powershell
Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/certs/enrollments/7/verify" `
  -Headers @{ Authorization = "Bearer $MENTOR_TOKEN" } `
  -ContentType "application/json" `
  -Body '{"action":"verify","remark":""}'
```

Expected response (`200 OK`):

```json
{
  "verification": {
    "enrollment_id": 7,
    "student_id": 5,
    "status": "approved",
    "reviewer_id": 3
  }
}
```

### 14. Student checks the verified enrollment

```powershell
Invoke-RestMethod -Method Get -Uri "http://localhost:8080/api/certs/enrollments/7" `
  -Headers @{ Authorization = "Bearer $STUDENT_TOKEN" }
```

Expected response (`200 OK`): `enrollment.status = "verified"`, `enrollment.completion_status = "completed"`.

---

## Scenario 2: IDOR Protection (Cross-Student & Unassigned Mentor)

Uses seeded accounts:
- **Student A**: Casey (`id = 5`, `casey.student@example.test`)
- **Student B**: Taylor (`id = 6`, `taylor.student@example.test`), owner of seeded **Enrollment `4`** (`progress_percent = 60`, `status = "in_progress"`).

### 1. Student A logs in

```powershell
$studentA = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/auth/login" `
  -ContentType "application/json" `
  -Body '{"email":"casey.student@example.test","password":"password"}'
$TOKEN_A = $studentA.token
```

### 2. Student A attempts unauthorized read of Student B's enrollment (`id = 4`) and logs

```powershell
try {
  Invoke-RestMethod -Method Get -Uri "http://localhost:8080/api/certs/enrollments/4" `
    -Headers @{ Authorization = "Bearer $TOKEN_A" }
} catch {
  $_.Exception.Response.StatusCode.value__
}
try {
  Invoke-RestMethod -Method Get -Uri "http://localhost:8080/api/certs/enrollments/4/logs" `
    -Headers @{ Authorization = "Bearer $TOKEN_A" }
} catch {
  $_.Exception.Response.StatusCode.value__
}
```

Expected response (`403 Forbidden`):

```json
{ "message": "Insufficient permissions" }
```

### 3. Student A attempts unauthorized progress update on Student B's enrollment (`id = 4`)

```powershell
$idorBody = @'
{"progress_percent":95,"current_module":"Tampered"}
'@
try {
  Invoke-RestMethod -Method Put -Uri "http://localhost:8080/api/certs/enrollments/4/progress" `
    -Headers @{ Authorization = "Bearer $TOKEN_A" } `
    -ContentType "application/json" -Body $idorBody
} catch {
  $_.Exception.Response.StatusCode.value__
}
```

Expected response (`403 Forbidden`):

```json
{ "message": "Insufficient permissions" }
```

### 4. Confirm Student B's progress remains unchanged at 60%

```powershell
$studentB = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/auth/login" `
  -ContentType "application/json" `
  -Body '{"email":"taylor.student@example.test","password":"password"}'
Invoke-RestMethod -Method Get -Uri "http://localhost:8080/api/certs/enrollments/4" `
  -Headers @{ Authorization = "Bearer $($studentB.token)" }
```

Expected response (`200 OK`): `enrollment.progress_percent` is still `60`, `status` is still `"in_progress"`.

*(Bonus check: Unassigned mentor `riley.mentor@example.test` (`id = 4`) requesting `GET /api/certs/enrollments/4` or `POST /api/certs/enrollments/2/verify` also receives `403 Forbidden`.)*

---

## Scenario 3: Illegal Transition & Double Submission / Double Verification

Uses seeded **Enrollment `1`** owned by Casey (`id = 5`), which starts at `progress_percent = 35`, `status = "in_progress"`.

### 1. Student attempts to submit before reaching 100%

```powershell
$earlyBody = @'
{"proof_url":"https://certificates.example.test/early-submit"}
'@
try {
  Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/certs/enrollments/1/submit" `
    -Headers @{ Authorization = "Bearer $TOKEN_A" } `
    -ContentType "application/json" -Body $earlyBody
} catch {
  $_.Exception.Response.StatusCode.value__
}
```

Expected error response (`409 Conflict`):

```json
{ "message": "Enrollment must be at 100% and awaiting proof" }
```

### 2. Student updates progress to 100% and performs a valid submission

```powershell
Invoke-RestMethod -Method Put -Uri "http://localhost:8080/api/certs/enrollments/1/progress" `
  -Headers @{ Authorization = "Bearer $TOKEN_A" } `
  -ContentType "application/json" `
  -Body '{"progress_percent":100,"current_module":"Capstone","note":"Completed Google Data Analytics"}'

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/certs/enrollments/1/submit" `
  -Headers @{ Authorization = "Bearer $TOKEN_A" } `
  -ContentType "application/json" `
  -Body '{"proof_url":"https://certificates.example.test/casey-gda-2026"}'
```

Expected response: `201 Created`, enrollment transitions to `submitted`.

### 3. Student attempts a second submission without an intervening rejection

```powershell
$dupBody = @'
{"proof_url":"https://certificates.example.test/casey-gda-duplicate"}
'@
try {
  Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/certs/enrollments/1/submit" `
    -Headers @{ Authorization = "Bearer $TOKEN_A" } `
    -ContentType "application/json" -Body $dupBody
} catch {
  $_.Exception.Response.StatusCode.value__
}
```

Expected error response (`409 Conflict`):

```json
{ "message": "Completion proof has already been submitted" }
```

### 4. Mentor approves the submitted enrollment

```powershell
$mentor = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/auth/login" `
  -ContentType "application/json" `
  -Body '{"email":"morgan.mentor@example.test","password":"password"}'

Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/certs/enrollments/1/verify" `
  -Headers @{ Authorization = "Bearer $($mentor.token)" } `
  -ContentType "application/json" `
  -Body '{"action":"verify","remark":""}'
```

Expected response (`200 OK`): `verification.status = "approved"`, enrollment transitions to `verified`.

### 5. Mentor attempts a second conflicting decision

```powershell
$conflictBody = @'
{"action":"reject","remark":"Attempted conflicting decision"}
'@
try {
  Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/certs/enrollments/1/verify" `
    -Headers @{ Authorization = "Bearer $($mentor.token)" } `
    -ContentType "application/json" -Body $conflictBody
} catch {
  $_.Exception.Response.StatusCode.value__
}
```

Expected error response (`409 Conflict`):

```json
{ "message": "Enrollment is not in submitted state or verification was already decided" }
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

## Complete workflow and acceptance examples

These examples use the actual `/api` routes and response envelopes. Replace path IDs with the IDs returned by earlier requests. All requests below require a bearer JWT unless explicitly marked public. Use the `admin` token for certification management, the `student` token for enrollment/progress/proof actions, and a `mentor` token assigned to the student for review.

### Successful workflow (including a rejected proof followed by approval)

1. **Admin creates and edits an open certification.** `POST /api/certifications` requires an admin JWT:

   ```http
   POST http://localhost:8080/api/certifications
   Authorization: Bearer <ADMIN_JWT>
   Content-Type: application/json
   ```

   ```json
   {
     "title": "Workflow Demo Certification",
     "description": "A demo course used to verify the complete workflow.",
     "provider": "Demo Provider",
     "category": "Workflow Testing",
     "difficulty": "beginner",
     "duration": 8,
     "skills": ["API integration"],
     "enrollment_open": 1,
     "status": 1
   }
   ```

   Expected: `201 Created`, `{"certification":{...}}`. The returned certification object contains its generated `id`, values above, `created_by`, timestamps and `status`. Edit that record using `PUT /api/certifications/{certification_id}` with an admin JWT; omitted fields stay unchanged:

   ```json
   {"title":"Workflow Demo Certification - Updated","enrollment_open":1}
   ```

   Expected: `200 OK`, `{"certification":{...}}` with the edited title and open enrollment. Enrollment availability can also be closed by sending `{"enrollment_open":0}` in the same `PUT`, then reopened with `{"enrollment_open":1}`.

2. **Student discovers and enrolls.** `GET /api/certifications` is public and returns the active catalogue. Enrollment requires a student JWT:

   ```http
   POST http://localhost:8080/api/enrollments
   Authorization: Bearer <STUDENT_JWT>
   Content-Type: application/json
   ```

   ```json
   {"certification_id": 42}
   ```

   Replace `42` with the ID returned by certification creation. Expected: `201 Created`, `{"enrollment":{...}}` with a generated `id`, `student_id` from the JWT, certification summary, `progress_percent:0`, `status:"enrolled"`, and `active:true`.

3. **Student records progress and reads its history.** `POST /api/enrollments/{enrollment_id}/progress` requires the owning student's JWT:

   ```json
   {
     "progress_percent": 100,
     "current_module": "Final assessment",
     "completed_modules": ["Course modules", "Final assessment"],
     "note": "Completed the course."
   }
   ```

   Expected: `201 Created`, `{"progress":{...}}`; the record has `progress_percent:100` and `enrollment_status:"pending_completion"`. `GET /api/enrollments/{enrollment_id}/progress` with the same student JWT returns `200 OK`, `{"progress":[...]}` in chronological order.

4. **Student submits proof.** `POST /api/enrollments/{enrollment_id}/proof` requires the owning student's JWT and an enrollment at 100%:

   ```json
   {"proof_reference":"DEMO-CERT-2026"}
   ```

   Expected: `201 Created`, `{"verification":{...}}` with the same `enrollment_id`, `student_id` from the JWT, `status:"pending"`, and the submitted `proof_reference`.

5. **Assigned mentor rejects with a reason, then approves the corrected resubmission.** `GET /api/verifications/pending` requires a mentor or admin JWT; mentors only receive assigned students' requests. To reject, send `POST /api/verifications/{verification_id}/reject` with the assigned mentor's JWT:

   ```json
   {"reason":"Please provide an official certificate verification URL."}
   ```

   Expected: `200 OK`, `{"verification":{...}}` with `status:"rejected"`, `reviewer_id`, `decided_at`, and `rejection_reason`. The student may resubmit proof for the rejected enrollment. The assigned mentor can then approve the new pending verification using `POST /api/verifications/{new_verification_id}/approve` with no body.

   Expected: `200 OK`, `{"verification":{...}}` with `status:"approved"` and the reviewer ID. `GET /api/enrollments/{enrollment_id}` as the student returns the updated enrollment with `status:"verified"` and `completion_status:"completed"`.

6. **Admin uses the implemented delete behavior.** `DELETE /api/certifications/{certification_id}` requires an admin JWT. Expected: `200 OK`, `{"message":"Certification deactivated"}`. This is a soft deactivation: the certification disappears from public active listings, while prior enrollment and verification history remain stored.

### IDOR attempt: another student's enrollment returns 403

First obtain a student JWT for a different student from the one who owns the enrollment. Do not send an ownership ID in the request body; ownership is derived from the JWT.

```http
GET http://localhost:8080/api/enrollments/<OTHER_STUDENTS_ENROLLMENT_ID>/progress
Authorization: Bearer <DIFFERENT_STUDENT_JWT>
```

Expected: `403 Forbidden`, `{"message":"Insufficient permissions"}`. The same ownership check protects enrollment details, progress writes, proof submission, and verification history.

### Invalid status transition is rejected

Student lifecycle transitions cannot mark completion as verified; verification must use the audited approval endpoint.

```http
PATCH http://localhost:8080/api/enrollments/<OWN_ENROLLMENT_ID>/status
Authorization: Bearer <STUDENT_JWT>
Content-Type: application/json
```

```json
{"status":"verified"}
```

Expected: `409 Conflict`, `{"message":"Invalid enrollment status transition"}`. A valid `{"status":"in_progress"}` transition from `enrolled` returns `200 OK` with `{"enrollment":{...}}`.

### Duplicate proof submission is rejected

After the first proof submission changes the enrollment to `submitted`, submitting a second proof before a rejection/resubmission opportunity is blocked:

```http
POST http://localhost:8080/api/enrollments/<SUBMITTED_ENROLLMENT_ID>/proof
Authorization: Bearer <OWNING_STUDENT_JWT>
Content-Type: application/json
```

```json
{"proof_reference":"DUPLICATE-ATTEMPT"}
```

Expected: `409 Conflict`, `{"message":"Enrollment must be at 100% and awaiting proof"}`. The original verification record remains in the audit history.

### Duplicate verification decision is rejected

Repeating an approve/reject decision for an already-decided verification requires a mentor or admin JWT and returns `409 Conflict`, `{"message":"Verification has already been decided"}`. The original reviewer, decision timestamp, and proof remain unchanged.
