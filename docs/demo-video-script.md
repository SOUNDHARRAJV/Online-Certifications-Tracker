# Demo Video Recording Script (5–8 Minutes)

Use this step-by-step sequence to record your 5–8 minute walkthrough video.

## Pre-Recording Setup (Before Starting Recording)
1. Initialize and seed a clean MySQL database (`database/schema.sql` + `database/seed.sql`), or start the stack via `docker compose up -d --build`.
2. Prepare a small sample PDF file (`sample-certificate.pdf`) on your desktop for the proof upload step.
3. Have a terminal window ready alongside the browser (`http://localhost:5173` or `http://localhost:3000`).

---

## Scene 1: Architecture & Health Check (0:00 – 0:45)
- Show `GET http://localhost:8080/api/health` returning `{"database":"connected","message":"API is running","success":true}`.
- Briefly show the project layout (`backend/`, `frontend/`, `database/`) and explain the Go + Gin + React + MySQL + JWT + RBAC stack.

## Scene 2: Admin — Catalog CRUD & Student Assignment (0:45 – 2:15)
1. Open the app and log in as **Admin** (`avery.admin@example.test` / `password`).
2. Navigate to **Certifications** (`/admin/certifications`).
3. Highlight that soft-deleted items are excluded from the default `Active (Default)` list.
4. Click **+ New Certification**, create `"Cloud Native Security"` (Coursera/Internal, 25 hrs, Open), and show it appears in the list.
5. Demonstrate **Edit**, **Close Enroll** / **Open Enroll**, and **Delete** (soft delete `status = 0`) on a test entry with confirmation dialog.
6. Navigate to **Enrollments** (`/admin/enrollments`), assign a closed certification (`CompTIA Security+`) to `Taylor Student`, and briefly show **Override Progress** (mentioning the mandatory audit reason).

## Scene 3: Student — Browse, Self-Enroll, Progress History & File Upload (2:15 – 4:15)
1. Log out and sign in as **Student** (`casey.student@example.test` / `password`).
2. Open **Catalogue** (`/student/catalogue`); verify closed and soft-deleted certifications are hidden.
3. Enroll in `"Cloud Native Security"`; show initial `0%` / `Enrolled` status.
4. Log progress updates: `20%` -> `55%` -> `100%` with module names and notes.
5. Scroll to **Progress History** timeline and show all 3 chronological entries with **Previous Update** and **Latest Update** distinctions.
6. Show decreasing progress is blocked (`409` / validation error).
7. Upload `sample-certificate.pdf` in the **Completion Proof & Verification** section and click **Submit for verification** -> status becomes `Submitted` (`Pending Verification`).

## Scene 4: Mentor — Verification, Proof Preview, Reject & Approve (4:15 – 6:00)
1. Log out and sign in as **Mentor** (`morgan.mentor@example.test` / `password`).
2. Open **Assigned Students** (`/mentor/students`) and note Morgan only sees Casey and Taylor (not Quinn, who is mapped to Riley).
3. Open **Verification Centre** (`/mentor/verifications`).
4. Expand **Progress Logs** on Casey's submission, click **Preview Proof** to show the authenticated PDF modal, and demonstrate **Reject** with a mandatory remark (first showing empty remark validation).
5. Switch briefly back to Casey Student to show the rejection remark banner, resubmit proof, then return to Morgan Mentor and click **Approve**.
6. Return to Casey Student to confirm the enrollment is now **Verified** and read-only.

## Scene 5: Security & API Verification in Terminal (6:00 – 7:15)
- Run quick curl checks from `docs/api-demos.md`:
  - Student A trying to read/update Student B's enrollment -> `403 Forbidden`.
  - Unassigned Mentor (`riley.mentor@example.test`) trying to verify Casey's submission -> `403 Forbidden`.
  - Double submission / double verification -> `409 Conflict`.
  - Invalid enrollment ID (`/api/enrollments/0`) -> `400 Bad Request`.
- Run `go test ./...` and `npm test` to show automated backend, security, and frontend tests passing.
