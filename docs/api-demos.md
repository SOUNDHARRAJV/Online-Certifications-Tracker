# API Demonstrations

All examples below use the actual implemented routes under `/api` (default `http://localhost:8080/api`) and the seeded accounts in `database/seed.sql` (local development password: `password`).

> **Note:** Both the primary REST paths (`/api/certifications/...`, `/api/enrollments/...`, `/api/verifications/...`) and the compatibility aliases (`/api/certs/...`) are registered and supported.

---

## 1. Happy Path (End-to-End Curl Sequence)

### 1.1 Admin Login
```bash
ADMIN_LOGIN=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"avery.admin@example.test","password":"password"}')
echo "$ADMIN_LOGIN"
ADMIN_TOKEN=$(echo "$ADMIN_LOGIN" | node -e "const d=JSON.parse(require('fs').readFileSync(0,'utf8')); console.log(d.token)")
```

### 1.2 Create Certification (Initially Closed)
```bash
CERT_RES=$(curl -s -X POST http://localhost:8080/api/certifications \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Go Security Engineering",
    "description": "Hands-on secure backend engineering with Go and MySQL.",
    "provider": "IECC Academy",
    "category": "Security",
    "difficulty": "intermediate",
    "duration": 24,
    "skills": ["Go", "MySQL", "AppSec"],
    "url": "https://portal.institute.example.test/go-security",
    "enrollment_open": 0,
    "status": 1
  }')
echo "$CERT_RES"
CERT_ID=$(echo "$CERT_RES" | node -e "const d=JSON.parse(require('fs').readFileSync(0,'utf8')); console.log(d.certification.id)")
```

### 1.3 Open Enrollment on Certification
```bash
curl -s -X PUT "http://localhost:8080/api/certifications/$CERT_ID" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"enrollment_open": 1}'
```

### 1.4 Student Login (`casey.student@example.test`, ID 5)
```bash
STUDENT_LOGIN=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"casey.student@example.test","password":"password"}')
STUDENT_TOKEN=$(echo "$STUDENT_LOGIN" | node -e "const d=JSON.parse(require('fs').readFileSync(0,'utf8')); console.log(d.token)")
```

### 1.5 Student Self-Enrollment (`0%`, `enrolled`)
```bash
ENROLL_RES=$(curl -s -X POST "http://localhost:8080/api/certifications/$CERT_ID/enroll" \
  -H "Authorization: Bearer $STUDENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{}')
echo "$ENROLL_RES"
ENROLLMENT_ID=$(echo "$ENROLL_RES" | node -e "const d=JSON.parse(require('fs').readFileSync(0,'utf8')); console.log(d.enrollment.id)")
```

### 1.6 Update Progress to 20% (`enrolled` -> `in_progress`)
```bash
curl -s -X PUT "http://localhost:8080/api/enrollments/$ENROLLMENT_ID/progress" \
  -H "Authorization: Bearer $STUDENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"progress_percent":20,"current_module":"Module 1: Auth","completed_modules":["Module 1: Auth"],"note":"Completed JWT basics"}'
```

### 1.7 Update Progress to 55%
```bash
curl -s -X PUT "http://localhost:8080/api/enrollments/$ENROLLMENT_ID/progress" \
  -H "Authorization: Bearer $STUDENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"progress_percent":55,"current_module":"Module 2: SQL Security","completed_modules":["Module 1: Auth","Module 2: SQL Security"],"note":"Finished parameterized queries"}'
```

### 1.8 Update Progress to 100%
```bash
curl -s -X PUT "http://localhost:8080/api/enrollments/$ENROLLMENT_ID/progress" \
  -H "Authorization: Bearer $STUDENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"progress_percent":100,"current_module":"Module 3: Final Exam","completed_modules":["Module 1: Auth","Module 2: SQL Security","Module 3: Final Exam"],"note":"Passed final project"}'
```

### 1.9 Retrieve Chronological Progress History (3 Entries)
```bash
curl -s -X GET "http://localhost:8080/api/enrollments/$ENROLLMENT_ID/logs" \
  -H "Authorization: Bearer $STUDENT_TOKEN"
```

### 1.10 Upload Certificate Proof (PDF/JPG/PNG Multipart) & Submit
```bash
# Create a minimal valid PDF for testing
printf '%%PDF-1.4\n1 0 obj\n<<>>\nendobj\n' > /tmp/sample-proof.pdf

SUBMIT_RES=$(curl -s -X POST "http://localhost:8080/api/enrollments/$ENROLLMENT_ID/submit" \
  -H "Authorization: Bearer $STUDENT_TOKEN" \
  -F "file=@/tmp/sample-proof.pdf;type=application/pdf" \
  -F "proof_reference=IECC-2026-001")
echo "$SUBMIT_RES"
VERIFICATION_ID=$(echo "$SUBMIT_RES" | node -e "const d=JSON.parse(require('fs').readFileSync(0,'utf8')); console.log(d.verification.id)")
```

*(JSON submissions with `proof_url` and/or `proof_reference` are also accepted on `POST /api/enrollments/:id/proof` and `POST /api/enrollments/:id/submit`.)*

### 1.11 Mentor Login (`morgan.mentor@example.test`, assigned to Casey)
```bash
MENTOR_LOGIN=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"morgan.mentor@example.test","password":"password"}')
MENTOR_TOKEN=$(echo "$MENTOR_LOGIN" | node -e "const d=JSON.parse(require('fs').readFileSync(0,'utf8')); console.log(d.token)")
```

### 1.12 Retrieve Pending Submissions & Download Proof File
```bash
curl -s -X GET http://localhost:8080/api/verifications/pending \
  -H "Authorization: Bearer $MENTOR_TOKEN"

curl -i -s -X GET "http://localhost:8080/api/verifications/$VERIFICATION_ID/proof" \
  -H "Authorization: Bearer $MENTOR_TOKEN" --output /tmp/downloaded-proof.pdf
```

### 1.13 Mentor Approves Verification (`submitted` -> `verified`)
```bash
curl -s -X POST "http://localhost:8080/api/verifications/$VERIFICATION_ID/approve" \
  -H "Authorization: Bearer $MENTOR_TOKEN"
```

### 1.14 Student Retrieves Verified Enrollment
```bash
curl -s -X GET "http://localhost:8080/api/enrollments/$ENROLLMENT_ID" \
  -H "Authorization: Bearer $STUDENT_TOKEN"
```
Expected status: `"status":"verified"`, `"completion_status":"completed"`, `"progress_percent":100`.

---

## 2. IDOR Blocked (Student B vs Student A — Expected HTTP 403)

Seeded `casey.student@example.test` (ID 5) owns enrollment `1`. Seeded `taylor.student@example.test` (ID 6) attempts to update Casey's enrollment `1`:

```bash
TAYLOR_TOKEN=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"taylor.student@example.test","password":"password"}' | \
  node -e "const d=JSON.parse(require('fs').readFileSync(0,'utf8')); console.log(d.token)")

curl -i -s -X PUT http://localhost:8080/api/enrollments/1/progress \
  -H "Authorization: Bearer $TAYLOR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"progress_percent":90,"current_module":"Hijack"}'
```

Expected response (`HTTP/1.1 403 Forbidden`):
```json
{"message":"Insufficient permissions"}
```

---

## 3. Illegal Transitions & Double Submission / Verification (Expected HTTP 409)

### 3.1 Double Submission (Seeded Enrollment `2` is already `submitted`)
```bash
CASEY_TOKEN=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"casey.student@example.test","password":"password"}' | \
  node -e "const d=JSON.parse(require('fs').readFileSync(0,'utf8')); console.log(d.token)")

curl -i -s -X POST http://localhost:8080/api/enrollments/2/submit \
  -H "Authorization: Bearer $CASEY_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"proof_url":"https://certificates.example.test/duplicate"}'
```
Expected response (`HTTP/1.1 409 Conflict`):
```json
{"message":"Completion proof has already been submitted"}
```

### 3.2 Verification Before Submission (Seeded Enrollment `1` is `in_progress`, 35%)
```bash
curl -i -s -X POST http://localhost:8080/api/certs/enrollments/1/verify \
  -H "Authorization: Bearer $MENTOR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"action":"verify"}'
```
Expected response (`HTTP/1.1 409 Conflict`):
```json
{"message":"Enrollment is not in submitted state or verification was already decided"}
```

### 3.3 Double Verification (Seeded Verification `2` is already `approved`)
```bash
curl -i -s -X POST http://localhost:8080/api/verifications/2/approve \
  -H "Authorization: Bearer $MENTOR_TOKEN"
```
Expected response (`HTTP/1.1 409 Conflict`):
```json
{"message":"Verification has already been decided"}
```

---

## 4. Mentor Mapping Enforcement (Unrelated Mentor — Expected HTTP 403)

Seeded `riley.mentor@example.test` (ID 4) is assigned only to Quinn Student (ID 7), NOT Casey Student (ID 5). Riley attempts to approve Casey's pending verification `1` (enrollment `2`):

```bash
RILEY_TOKEN=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"riley.mentor@example.test","password":"password"}' | \
  node -e "const d=JSON.parse(require('fs').readFileSync(0,'utf8')); console.log(d.token)")

curl -i -s -X POST http://localhost:8080/api/verifications/1/approve \
  -H "Authorization: Bearer $RILEY_TOKEN"
```
Expected response (`HTTP/1.1 403 Forbidden`):
```json
{"message":"Insufficient permissions"}
```

---

## 5. Invalid IDs & Missing Records

```bash
# Zero / Non-numeric ID -> 400 Bad Request
curl -i -s -X GET http://localhost:8080/api/enrollments/0 -H "Authorization: Bearer $CASEY_TOKEN"
curl -i -s -X GET http://localhost:8080/api/enrollments/abc -H "Authorization: Bearer $CASEY_TOKEN"

# Nonexistent record -> 404 Not Found
curl -i -s -X GET http://localhost:8080/api/enrollments/999999 -H "Authorization: Bearer $CASEY_TOKEN"
```
