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
