# 5–8 minute demonstration script

Target runtime: about 6 minutes. Record the actual web application and use only the isolated `online_certifications_tracker_test` database. Seed accounts are development-only; enter their password off camera and never display passwords, bearer tokens, browser storage, or private credentials.

## Before recording

1. Confirm the test database has the final schema and the seven seed accounts. Do not run migrations 001–007 against a fresh database and do not point this demo at `online_certifications_tracker`.
2. Start the backend in one PowerShell window:

   ```powershell
   Set-Location backend
   $env:DB_NAME = "online_certifications_tracker_test"
   $env:APP_PORT = "8081"
   $env:CORS_ALLOWED_ORIGINS = "http://localhost:5174"
   go run ./cmd/server
   ```

3. Start the frontend in a second PowerShell window:

   ```powershell
   Set-Location frontend
   $env:VITE_API_BASE_URL = "http://localhost:8081/api"
   npm run dev -- --host 127.0.0.1 --port 5174
   ```

4. Confirm `GET http://localhost:8081/api/health` returns HTTP 200 and `{"database":"connected","message":"API is running","success":true}`. Open `http://localhost:5174`.
5. Use the seeded accounts from the README: Avery Admin, Casey Student, Morgan Mentor, and Taylor Student. Morgan is assigned to Casey; Taylor is a different student for the IDOR attempt. Sign in before recording each role segment, or pause recording during account changes so passwords never appear.
6. Prepare API token variables before the IDOR segment without echoing their values. Keep bearer tokens out of screen recordings, terminal history, and output.

## Recording sequence

| Time | Screen and action | Narration / expected evidence |
|---|---|---|
| 0:00–0:30 | Show the app title and sign in as Avery Admin. | Introduce the tracker as a MySQL-backed role-based workflow for certification discovery, progress tracking, and proof review. |
| 0:30–1:35 | Open **Certification Administration**. Create a new open certification with a title, provider, category, difficulty, duration, skills, and description. Edit the title, close enrollment, save, then edit it again and reopen enrollment. | Point out the admin-only controls and that the table reflects the API response. Show the open/closed state updating. |
| 1:35–2:05 | Sign in as Casey Student and open the certification catalogue. Enroll in the demo certification. | Show the new certification in the catalogue and its new enrollment detail page. |
| 2:05–3:00 | On the detail page, save a 50% progress milestone and then a 100% milestone with module names. | Show the progress bar and chronological history changing after successful API writes. |
| 3:00–3:30 | Submit a certificate reference from the proof form. | Show the pending proof and the enrollment waiting for review. |
| 3:30–4:15 | Sign in as Morgan Mentor and open **Verification Centre**. Reject Casey's submission with a concise reason. | Show that the assigned mentor can see Casey's submitted proof, record a rejection reason, and that the pending count updates. |
| 4:15–4:45 | Sign in again as Casey. Open the enrollment. Resubmit a corrected proof reference. | Show the original rejected record and rejection reason remain in the history while the corrected proof enters the pending queue. |
| 4:45–5:20 | Sign in as Morgan and approve the corrected submission. | Show the pending count drop and the decision appear in verification history. |
| 5:20–5:45 | Sign in as Casey and revisit the enrollment. | Show the verified/completed status alongside the earlier progress and proof history. |
| 5:45–6:10 | Sign in as Avery, deactivate the demo certification using the **Deactivate** action. Filter to inactive records. | Explain that “delete” is implemented as soft deactivation: the public catalogue hides the course while historical enrollment and verification data remain. |
| 6:10–6:40 | In a terminal with Taylor's student token held in a variable, request Casey's enrollment progress endpoint. Show only the HTTP status and JSON body. | Explain this is a cross-student IDOR attempt and the actual API denies it with HTTP 403. Do not show the JWT. |
| 6:40–6:50 | End on the 403 response or the app's role dashboard. | Recap that each role is limited to its intended operations and that progress and review decisions are audited. |

## IDOR request for the recording

Set `$caseyEnrollmentId` to the enrollment ID returned when Casey enrolled. Obtain Taylor's token in memory using the normal `/api/auth/login` flow without echoing the password or token, then run:

```powershell
$response = & curl.exe --silent --show-error --write-out "`nHTTP=%{http_code}" `
  --header ("Authorization: Bearer " + $taylorToken) `
  "http://localhost:8081/api/enrollments/$caseyEnrollmentId/progress"
Write-Output $response
```

Expected output:

```text
{"message":"Insufficient permissions"}
HTTP=403
```

The video has not been recorded by this repository task; this file is the recording setup, sequence, and narration guide.
