# Manual Testing Checklist

Execute these checks against a running backend (`http://localhost:8080/api`), frontend (`http://localhost:5173` or `http://localhost:3000`), and freshly initialized + seeded MySQL 8.0 database.

## 1. Authentication & Security
- [ ] Log in as seeded Admin (`avery.admin@example.test` / `password`), Mentor (`morgan.mentor@example.test` / `password`), and Student (`casey.student@example.test` / `password`).
- [ ] Verify unauthenticated requests to `/api/enrollments/me` return `401`.
- [ ] Tamper with the JWT in browser DevTools or curl and verify `401`.
- [ ] Deactivate a test user from Admin -> Users, then retry an API call with that user's existing JWT; verify `401` immediately.
- [ ] Attempt to visit `/admin` while logged in as Student; verify redirect back to `/student`.

## 2. Admin — Certification Catalog & Assignment
- [ ] Log in as Admin and open **Certifications**.
- [ ] Verify soft-deleted certification (#9 `Legacy Linux Systems Administration`) is hidden from the default `Active (Default)` list, and appears only when filtering by `Deleted / Inactive`.
- [ ] Create a new certification with invalid URL or `duration: 0`; confirm validation error.
- [ ] Create a valid certification, edit its title/hours, toggle **Close Enroll** -> **Open Enroll**, and **Delete** (soft delete `status = 0`).
- [ ] Open **Enrollments**, assign a closed active certification (#8 `CompTIA Security+`) to a student, and test **Override Progress** with and without a reason (empty reason blocked).

## 3. Student — Catalogue, Enrollment, Progress History & Proof Upload
- [ ] Log in as Student (`casey.student@example.test`).
- [ ] Confirm closed (#8) and soft-deleted (#9) certifications do NOT appear in **Catalogue**.
- [ ] Enroll in an open certification; confirm initial progress is `0%` and status is `enrolled`.
- [ ] Attempt first progress update with `0%`; verify error (`> 0%` required).
- [ ] Log progress updates at `20%`, `55%`, and `100%` with current module and notes.
- [ ] Attempt to decrease progress from `55%` to `30%`; verify `409 Conflict` / client guard.
- [ ] Inspect **Progress History** timeline; confirm chronological order and distinct **Latest Update** vs **Previous Update** badges.
- [ ] Attempt to upload a `.exe` or `.txt` renamed to `.pdf`; verify rejection (`400` / client-side validation).
- [ ] Upload a valid `.pdf` (or `.jpg`/`.png`) certificate file and submit for verification; confirm status transitions to `submitted` and re-submission is blocked (`409`).

## 4. Mentor — Pending Verifications, Mapping & Rejection Resubmission
- [ ] Log in as `morgan.mentor@example.test` (assigned to Casey & Taylor).
- [ ] Confirm Quinn Student (assigned to Riley Mentor) does NOT appear in Morgan's students or pending verifications.
- [ ] Click **Progress Logs** on Casey's pending submission and verify chronological history.
- [ ] Click **Preview Proof** and verify the uploaded PDF/image renders securely via authenticated blob fetch, and **Download** saves the file.
- [ ] Attempt **Reject** with empty reason; confirm blocked. Reject with a meaningful remark.
- [ ] Log in as Casey Student, verify the rejection remark banner is displayed, upload corrected proof, and resubmit.
- [ ] Log in as Morgan Mentor and **Approve** the submission.
- [ ] Verify Casey's enrollment is now `verified` (`completed`) and progress/proof controls are read-only.
