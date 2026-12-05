package routes_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"online-certifications-tracker/backend/internal/config"
	"online-certifications-tracker/backend/internal/database"
	"online-certifications-tracker/backend/internal/routes"
)

func TestMySQLIECCEndToEndCompliance(t *testing.T) {
	if os.Getenv("MYSQL_INTEGRATION") != "1" {
		t.Skip("set MYSQL_INTEGRATION=1 to run the full MySQL E2E compliance suite")
	}

	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test file")
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(filepath.Clean(filepath.Join(filepath.Dir(testFile), "..", ".."))); err != nil {
		t.Fatalf("chdir backend: %v", err)
	}
	defer func() { _ = os.Chdir(wd) }()

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("connect mysql: %v", err)
	}
	defer db.Close()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	if err := routes.Register(router, db, cfg); err != nil {
		t.Fatalf("register routes: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// 1. Verify all seed accounts log in with documented development password "password".
	adminToken := loginAs(t, router, "avery.admin@example.test", "password")
	morganToken := loginAs(t, router, "morgan.mentor@example.test", "password") // assigned to Casey (5) and Taylor (6)
	rileyToken := loginAs(t, router, "riley.mentor@example.test", "password")   // assigned to Quinn (7)
	caseyToken := loginAs(t, router, "casey.student@example.test", "password")
	taylorToken := loginAs(t, router, "taylor.student@example.test", "password")

	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("rand: %v", err)
	}
	suffix := hex.EncodeToString(buf)

	var createdCertID, closedCertID, softDelCertID uint64
	var enrollmentIDs []uint64
	defer func() {
		for _, eid := range enrollmentIDs {
			_, _ = db.ExecContext(ctx, "DELETE FROM certification_verifications WHERE enrollment_id = ?", eid)
			_, _ = db.ExecContext(ctx, "DELETE FROM certification_progress_logs WHERE enrollment_id = ?", eid)
			_, _ = db.ExecContext(ctx, "DELETE FROM certification_enrollments WHERE id = ?", eid)
		}
		for _, cid := range []uint64{createdCertID, closedCertID, softDelCertID} {
			if cid > 0 {
				_, _ = db.ExecContext(ctx, "DELETE FROM certifications WHERE id = ?", cid)
			}
		}
	}()

	// 2. GET /api/certs: student sees only active+open, admin sees all (including inactive #9 and closed #8).
	studentCertsRes := doJSON(t, router, http.MethodGet, "/api/certs?page_size=100", "", caseyToken)
	if studentCertsRes.Code != http.StatusOK {
		t.Fatalf("student GET /api/certs = %d, body=%s", studentCertsRes.Code, studentCertsRes.Body.String())
	}
	var studentCertList struct {
		Certifications []struct {
			ID             uint64 `json:"id"`
			Status         uint8  `json:"status"`
			EnrollmentOpen uint8  `json:"enrollment_open"`
		} `json:"certifications"`
	}
	mustDecode(t, studentCertsRes.Body.Bytes(), &studentCertList)
	for _, c := range studentCertList.Certifications {
		if c.Status != 1 || c.EnrollmentOpen != 1 {
			t.Fatalf("student saw non-open or inactive certification: %+v", c)
		}
	}

	adminCertsRes := doJSON(t, router, http.MethodGet, "/api/certs?page_size=100", "", adminToken)
	if adminCertsRes.Code != http.StatusOK {
		t.Fatalf("admin GET /api/certs = %d", adminCertsRes.Code)
	}
	var adminCertList struct {
		Certifications []struct {
			ID     uint64 `json:"id"`
			Status uint8  `json:"status"`
		} `json:"certifications"`
	}
	mustDecode(t, adminCertsRes.Body.Bytes(), &adminCertList)
	hasInactive := false
	for _, c := range adminCertList.Certifications {
		if c.Status == 0 {
			hasInactive = true
			break
		}
	}
	if !hasInactive {
		t.Fatal("admin GET /api/certs did not include inactive seed certification")
	}

	// 3. Admin creates an active open cert, a closed active cert, and soft-deletes a third cert.
	cfg.ProofUploadDir = t.TempDir()
	router = gin.New()
	if err := routes.Register(router, db, cfg); err != nil {
		t.Fatalf("re-register routes with temp proof dir: %v", err)
	}
	createRes := doJSON(t, router, http.MethodPost, "/api/certs", `{
		"title":"E2E Go Security `+suffix+`",
		"description":"End-to-end test certification",
		"provider":"IECC",
		"category":"Backend",
		"difficulty":"intermediate",
		"duration":15,
		"skills":["Go","MySQL"],
		"enrollment_open":1,
		"status":1
	}`, adminToken)
	if createRes.Code != http.StatusCreated {
		t.Fatalf("create cert = %d, body=%s", createRes.Code, createRes.Body.String())
	}
	var certResp struct {
		Certification struct {
			ID uint64 `json:"id"`
		} `json:"certification"`
	}
	mustDecode(t, createRes.Body.Bytes(), &certResp)
	createdCertID = certResp.Certification.ID

	closedRes := doJSON(t, router, http.MethodPost, "/api/certs", `{
		"title":"E2E Closed Cert `+suffix+`",
		"description":"Closed to self-enroll",
		"provider":"IECC",
		"category":"Security",
		"difficulty":"advanced",
		"duration":20,
		"skills":["AppSec"],
		"enrollment_open":0,
		"status":1
	}`, adminToken)
	if closedRes.Code != http.StatusCreated {
		t.Fatalf("create closed cert = %d, body=%s", closedRes.Code, closedRes.Body.String())
	}
	mustDecode(t, closedRes.Body.Bytes(), &certResp)
	closedCertID = certResp.Certification.ID

	delTargetRes := doJSON(t, router, http.MethodPost, "/api/certs", `{
		"title":"E2E Deleted Cert `+suffix+`",
		"description":"Will be soft-deleted",
		"provider":"IECC",
		"category":"Systems",
		"difficulty":"beginner",
		"duration":5,
		"skills":["CLI"],
		"enrollment_open":1,
		"status":1
	}`, adminToken)
	mustDecode(t, delTargetRes.Body.Bytes(), &certResp)
	softDelCertID = certResp.Certification.ID
	if res := doJSON(t, router, http.MethodDelete, "/api/certs/"+u64(softDelCertID), "", adminToken); res.Code != http.StatusOK {
		t.Fatalf("soft-delete cert = %d, body=%s", res.Code, res.Body.String())
	}
	// Soft-deleted cert rejects student & admin enrollments (404).
	if res := doJSON(t, router, http.MethodPost, "/api/certs/"+u64(softDelCertID)+"/enroll", `{}`, caseyToken); res.Code != http.StatusNotFound {
		t.Fatalf("student enroll soft-deleted cert = %d, want 404", res.Code)
	}
	if res := doJSON(t, router, http.MethodPost, "/api/certs/"+u64(softDelCertID)+"/enroll", `{"user_id":5}`, adminToken); res.Code != http.StatusNotFound {
		t.Fatalf("admin assign soft-deleted cert = %d, want 404", res.Code)
	}

	// 4. Student self-enrollment + duplicate + closed check + ignores user_id.
	if res := doJSON(t, router, http.MethodPost, "/api/certs/"+u64(closedCertID)+"/enroll", `{}`, caseyToken); res.Code != http.StatusNotFound {
		t.Fatalf("student self-enroll closed cert = %d, want 404", res.Code)
	}
	enrollRes := doJSON(t, router, http.MethodPost, "/api/certs/"+u64(createdCertID)+"/enroll", `{"user_id":6}`, caseyToken)
	if enrollRes.Code != http.StatusCreated {
		t.Fatalf("student enroll = %d, body=%s", enrollRes.Code, enrollRes.Body.String())
	}
	var enrResp struct {
		Enrollment struct {
			ID        uint64 `json:"id"`
			StudentID uint64 `json:"student_id"`
			Status    string `json:"status"`
			Progress  uint8  `json:"progress_percent"`
		} `json:"enrollment"`
	}
	mustDecode(t, enrollRes.Body.Bytes(), &enrResp)
	if enrResp.Enrollment.StudentID != 5 || enrResp.Enrollment.Status != "enrolled" || enrResp.Enrollment.Progress != 0 {
		t.Fatalf("unexpected initial enrollment: %+v", enrResp.Enrollment)
	}
	enrollmentID := enrResp.Enrollment.ID
	enrollmentIDs = append(enrollmentIDs, enrollmentID)

	if dup := doJSON(t, router, http.MethodPost, "/api/certs/"+u64(createdCertID)+"/enroll", `{}`, caseyToken); dup.Code != http.StatusConflict {
		t.Fatalf("duplicate enroll = %d, want 409", dup.Code)
	}

	// 5. Admin assignment on closed cert -> 201, rejects mentor user_id -> 400, missing user -> 404.
	if res := doJSON(t, router, http.MethodPost, "/api/certs/"+u64(closedCertID)+"/enroll", `{"user_id":3}`, adminToken); res.Code != http.StatusBadRequest {
		t.Fatalf("admin assign mentor = %d, want 400", res.Code)
	}
	if res := doJSON(t, router, http.MethodPost, "/api/certs/"+u64(closedCertID)+"/enroll", `{"user_id":999999}`, adminToken); res.Code != http.StatusNotFound {
		t.Fatalf("admin assign missing user = %d, want 404", res.Code)
	}
	assignRes := doJSON(t, router, http.MethodPost, "/api/certs/"+u64(closedCertID)+"/enroll", `{"user_id":6}`, adminToken)
	if assignRes.Code != http.StatusCreated {
		t.Fatalf("admin assign closed cert = %d, body=%s", assignRes.Code, assignRes.Body.String())
	}
	var assignedEnr struct {
		Enrollment struct {
			ID uint64 `json:"id"`
		} `json:"enrollment"`
	}
	mustDecode(t, assignRes.Body.Bytes(), &assignedEnr)
	enrollmentIDs = append(enrollmentIDs, assignedEnr.Enrollment.ID)

	// 6. Student cannot set status directly.
	if res := doJSON(t, router, http.MethodPatch, "/api/enrollments/"+u64(enrollmentID)+"/status", `{"status":"in_progress"}`, caseyToken); res.Code != http.StatusForbidden {
		t.Fatalf("direct student status set = %d, want 403", res.Code)
	}

	// 7. Progress tracking rules: 0% first update rejected (400), 20% -> in_progress, 10% -> 409, 100% -> in_progress.
	if res := doJSON(t, router, http.MethodPut, "/api/certs/enrollments/"+u64(enrollmentID)+"/progress", `{"progress_percent":0,"current_module":"Start"}`, caseyToken); res.Code != http.StatusBadRequest {
		t.Fatalf("first 0%% update = %d, want 400; body=%s", res.Code, res.Body.String())
	}
	if res := doJSON(t, router, http.MethodPut, "/api/certs/enrollments/"+u64(enrollmentID)+"/progress", `{"progress_percent":20,"current_module":"M1","note":"Started"}`, caseyToken); res.Code != http.StatusCreated {
		t.Fatalf("20%% update = %d, body=%s", res.Code, res.Body.String())
	}
	if res := doJSON(t, router, http.MethodPut, "/api/certs/enrollments/"+u64(enrollmentID)+"/progress", `{"progress_percent":10}`, caseyToken); res.Code != http.StatusConflict {
		t.Fatalf("decrease update = %d, want 409", res.Code)
	}
	// Submit before 100% -> 409
	if res := doJSON(t, router, http.MethodPost, "/api/certs/enrollments/"+u64(enrollmentID)+"/submit", `{"proof_url":"https://cert.example/early"}`, caseyToken); res.Code != http.StatusConflict {
		t.Fatalf("early submit = %d, want 409", res.Code)
	}
	if res := doJSON(t, router, http.MethodPut, "/api/certs/enrollments/"+u64(enrollmentID)+"/progress", `{"progress_percent":100,"current_module":"M5","note":"Done"}`, caseyToken); res.Code != http.StatusCreated {
		t.Fatalf("100%% update = %d, body=%s", res.Code, res.Body.String())
	}

	// 8. Admin override: mentor forbidden (403), admin decreases 100 -> 50 with reason, then restores 100.
	if res := doJSON(t, router, http.MethodPut, "/api/admin/enrollments/"+u64(enrollmentID)+"/progress", `{"progress_percent":50,"reason":"Mentor try"}`, morganToken); res.Code != http.StatusForbidden {
		t.Fatalf("mentor admin-override = %d, want 403", res.Code)
	}
	if res := doJSON(t, router, http.MethodPut, "/api/admin/enrollments/"+u64(enrollmentID)+"/progress", `{"progress_percent":50,"reason":"Audit rollback"}`, adminToken); res.Code != http.StatusOK {
		t.Fatalf("admin override down = %d, body=%s", res.Code, res.Body.String())
	}
	if res := doJSON(t, router, http.MethodPut, "/api/admin/enrollments/"+u64(enrollmentID)+"/progress", `{"progress_percent":100,"reason":"Audit restore"}`, adminToken); res.Code != http.StatusOK {
		t.Fatalf("admin override restore = %d, body=%s", res.Code, res.Body.String())
	}

	// 9. IDOR protection: Taylor cannot read/update Casey's enrollment; Riley (unassigned mentor) cannot read/verify Casey's enrollment.
	if res := doJSON(t, router, http.MethodGet, "/api/certs/enrollments/"+u64(enrollmentID), "", taylorToken); res.Code != http.StatusForbidden {
		t.Fatalf("cross-student read = %d, want 403", res.Code)
	}
	if res := doJSON(t, router, http.MethodPut, "/api/certs/enrollments/"+u64(enrollmentID)+"/progress", `{"progress_percent":100}`, taylorToken); res.Code != http.StatusForbidden {
		t.Fatalf("cross-student write = %d, want 403", res.Code)
	}
	if res := doJSON(t, router, http.MethodGet, "/api/certs/enrollments/"+u64(enrollmentID)+"/logs", "", rileyToken); res.Code != http.StatusForbidden {
		t.Fatalf("unassigned mentor logs = %d, want 403", res.Code)
	}

	// 10. Submit proof -> double submit 409 -> reject (empty remark 400, valid remark 200) -> resubmit -> approve -> double verify 409 -> verified read-only 409.
	if res := doJSON(t, router, http.MethodPost, "/api/certs/enrollments/"+u64(enrollmentID)+"/submit", `{"proof_url":"https://cert.example/`+suffix+`"}`, caseyToken); res.Code != http.StatusCreated {
		t.Fatalf("submit proof = %d, body=%s", res.Code, res.Body.String())
	}
	if res := doJSON(t, router, http.MethodPost, "/api/certs/enrollments/"+u64(enrollmentID)+"/submit", `{"proof_url":"https://cert.example/dup"}`, caseyToken); res.Code != http.StatusConflict {
		t.Fatalf("double submit = %d, want 409", res.Code)
	}
	if res := doJSON(t, router, http.MethodPost, "/api/certs/enrollments/"+u64(enrollmentID)+"/verify", `{"action":"verify"}`, rileyToken); res.Code != http.StatusForbidden {
		t.Fatalf("unassigned mentor verify = %d, want 403", res.Code)
	}
	if res := doJSON(t, router, http.MethodPost, "/api/certs/enrollments/"+u64(enrollmentID)+"/verify", `{"action":"reject","remark":""}`, morganToken); res.Code != http.StatusBadRequest {
		t.Fatalf("reject empty remark = %d, want 400", res.Code)
	}
	if res := doJSON(t, router, http.MethodPost, "/api/certs/enrollments/"+u64(enrollmentID)+"/verify", `{"action":"reject","remark":"Upload official credential ID"}`, morganToken); res.Code != http.StatusOK {
		t.Fatalf("reject = %d, body=%s", res.Code, res.Body.String())
	}
	if res := doJSON(t, router, http.MethodPost, "/api/certs/enrollments/"+u64(enrollmentID)+"/submit", `{"proof_reference":"CRED-`+suffix+`"}`, caseyToken); res.Code != http.StatusCreated {
		t.Fatalf("resubmit = %d, body=%s", res.Code, res.Body.String())
	}
	if res := doJSON(t, router, http.MethodPost, "/api/certs/enrollments/"+u64(enrollmentID)+"/verify", `{"action":"verify","remark":""}`, morganToken); res.Code != http.StatusOK {
		t.Fatalf("verify approve = %d, body=%s", res.Code, res.Body.String())
	}
	if res := doJSON(t, router, http.MethodPost, "/api/certs/enrollments/"+u64(enrollmentID)+"/verify", `{"action":"reject","remark":"Too late"}`, morganToken); res.Code != http.StatusConflict {
		t.Fatalf("double verify = %d, want 409", res.Code)
	}
	if res := doJSON(t, router, http.MethodPut, "/api/certs/enrollments/"+u64(enrollmentID)+"/progress", `{"progress_percent":100}`, caseyToken); res.Code != http.StatusConflict {
		t.Fatalf("verified student progress write = %d, want 409", res.Code)
	}
	if res := doJSON(t, router, http.MethodPut, "/api/admin/enrollments/"+u64(enrollmentID)+"/progress", `{"progress_percent":90,"reason":"Break check"}`, adminToken); res.Code != http.StatusConflict {
		t.Fatalf("verified admin override = %d, want 409", res.Code)
	}

	// 10b. Multipart PDF proof upload + authenticated download + IDOR 403 on Taylor's assigned enrollment.
	if res := doJSON(t, router, http.MethodPut, "/api/enrollments/"+u64(assignedEnr.Enrollment.ID)+"/progress", `{"progress_percent":100,"current_module":"Final","note":"Ready"}`, taylorToken); res.Code != http.StatusCreated {
		t.Fatalf("taylor 100%% progress = %d, body=%s", res.Code, res.Body)
	}
	var mpBody bytes.Buffer
	mpWriter := multipart.NewWriter(&mpBody)
	part, err := mpWriter.CreateFormFile("file", "taylor-cert.pdf")
	if err != nil {
		t.Fatalf("create multipart file: %v", err)
	}
	_, _ = part.Write([]byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n"))
	_ = mpWriter.WriteField("proof_reference", "PDF-"+suffix)
	_ = mpWriter.Close()
	mpReq := httptest.NewRequest(http.MethodPost, "/api/enrollments/"+u64(assignedEnr.Enrollment.ID)+"/submit", &mpBody)
	mpReq.Header.Set("Content-Type", mpWriter.FormDataContentType())
	mpReq.Header.Set("Authorization", "Bearer "+taylorToken)
	mpRec := httptest.NewRecorder()
	router.ServeHTTP(mpRec, mpReq)
	if mpRec.Code != http.StatusCreated {
		t.Fatalf("multipart submit = %d, body=%s", mpRec.Code, mpRec.Body.String())
	}
	var pdfVer struct {
		Verification struct {
			ID           uint64 `json:"id"`
			ProofFileURL string `json:"proof_file_url"`
		} `json:"verification"`
	}
	mustDecode(t, mpRec.Body.Bytes(), &pdfVer)
	if pdfVer.Verification.ProofFileURL == "" {
		t.Fatalf("missing proof_file_url in response: %s", mpRec.Body.String())
	}
	if dl := doJSON(t, router, http.MethodGet, pdfVer.Verification.ProofFileURL, "", morganToken); dl.Code != http.StatusOK {
		t.Fatalf("assigned mentor proof download = %d, want 200", dl.Code)
	}
	if dlIDOR := doJSON(t, router, http.MethodGet, pdfVer.Verification.ProofFileURL, "", caseyToken); dlIDOR.Code != http.StatusForbidden {
		t.Fatalf("unrelated student proof download = %d, want 403", dlIDOR.Code)
	}
	if dlUnassigned := doJSON(t, router, http.MethodGet, pdfVer.Verification.ProofFileURL, "", rileyToken); dlUnassigned.Code != http.StatusForbidden {
		t.Fatalf("unassigned mentor proof download = %d, want 403", dlUnassigned.Code)
	}

	// 11. Soft-deleted enrollment must never leak from any endpoint.
	if _, err := db.ExecContext(ctx, "UPDATE certification_enrollments SET status = 0 WHERE id = ?", enrollmentID); err != nil {
		t.Fatalf("soft-delete enrollment: %v", err)
	}
	if res := doJSON(t, router, http.MethodGet, "/api/certs/enrollments/"+u64(enrollmentID), "", caseyToken); res.Code != http.StatusNotFound {
		t.Fatalf("soft-deleted enrollment detail = %d, want 404", res.Code)
	}
	if res := doJSON(t, router, http.MethodGet, "/api/certs/enrollments/"+u64(enrollmentID)+"/logs", "", adminToken); res.Code != http.StatusNotFound {
		t.Fatalf("soft-deleted enrollment logs = %d, want 404", res.Code)
	}

	// 12. Invalid / zero / non-numeric IDs return 400.
	for _, bad := range []string{"/api/certs/enrollments/0", "/api/certs/enrollments/abc", "/api/certs/enrollments/0/logs", "/api/certs/enrollments/abc/logs"} {
		if res := doJSON(t, router, http.MethodGet, bad, "", adminToken); res.Code != http.StatusBadRequest {
			t.Fatalf("GET %s = %d, want 400", bad, res.Code)
		}
	}

	// 13. Registration, authentication failures, invalid JSON payloads, mentor assignment restrictions, and DB rollback integrity.
	regEmail := "e2e-reg-" + suffix + "@test.local"
	defer func() {
		_, _ = db.ExecContext(ctx, "DELETE FROM mentor_student_mapping WHERE student_id IN (SELECT id FROM users WHERE email = ?)", regEmail)
		_, _ = db.ExecContext(ctx, "DELETE FROM users WHERE email = ?", regEmail)
	}()

	// Register ignores injected role:"admin" and creates student; duplicate email returns 409.
	regRes := doJSON(t, router, http.MethodPost, "/api/auth/register", `{"name":"E2E Registered","email":"`+regEmail+`","password":"ValidPassword123","role":"admin"}`, "")
	if regRes.Code != http.StatusCreated {
		t.Fatalf("register = %d, body=%s", regRes.Code, regRes.Body.String())
	}
	var regUser struct {
		User struct {
			ID   uint64 `json:"id"`
			Role string `json:"role"`
		} `json:"user"`
	}
	mustDecode(t, regRes.Body.Bytes(), &regUser)
	if regUser.User.Role != "student" {
		t.Fatalf("registered role = %q, want student", regUser.User.Role)
	}
	if dupReg := doJSON(t, router, http.MethodPost, "/api/auth/register", `{"name":"Dup","email":"`+regEmail+`","password":"ValidPassword123"}`, ""); dupReg.Code != http.StatusConflict {
		t.Fatalf("duplicate register = %d, want 409", dupReg.Code)
	}

	// Auth failures: wrong password, tampered token, missing auth.
	if badLogin := doJSON(t, router, http.MethodPost, "/api/auth/login", `{"email":"`+regEmail+`","password":"WrongPassword123"}`, ""); badLogin.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password login = %d, want 401", badLogin.Code)
	}
	if badToken := doJSON(t, router, http.MethodGet, "/api/certs/enrollments/mine", "", caseyToken+"tampered"); badToken.Code != http.StatusUnauthorized {
		t.Fatalf("tampered token = %d, want 401", badToken.Code)
	}
	if noAuth := doJSON(t, router, http.MethodGet, "/api/certs/enrollments/mine", "", ""); noAuth.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth = %d, want 401", noAuth.Code)
	}

	// Invalid JSON payloads return 400.
	for _, invalid := range []struct {
		method, path, body, tok string
	}{
		{http.MethodPost, "/api/certs", `{not-json`, adminToken},
		{http.MethodPost, "/api/certs/" + u64(createdCertID) + "/enroll", `{"user_id":0}`, adminToken},
		{http.MethodPut, "/api/certs/enrollments/" + u64(assignedEnr.Enrollment.ID) + "/progress", `{"progress_percent":105}`, taylorToken},
		{http.MethodPost, "/api/certs/enrollments/" + u64(assignedEnr.Enrollment.ID) + "/submit", `{"proof_url":"javascript:alert(1)"}`, taylorToken},
		{http.MethodPut, "/api/admin/enrollments/" + u64(assignedEnr.Enrollment.ID) + "/progress", `{"progress_percent":20,"reason":""}`, adminToken},
	} {
		if res := doJSON(t, router, invalid.method, invalid.path, invalid.body, invalid.tok); res.Code != http.StatusBadRequest {
			t.Fatalf("invalid payload %s %s = %d, want 400; body=%s", invalid.method, invalid.path, res.Code, res.Body.String())
		}
	}

	// Mentor assignment restrictions: invalid roles (422), self-assignment (400), duplicate (409), reassignment history, end assignment.
	if res := doJSON(t, router, http.MethodPost, "/api/admin/mentor-assignments", `{"mentor_id":5,"student_id":5}`, adminToken); res.Code != http.StatusBadRequest {
		t.Fatalf("self mentor assignment = %d, want 400", res.Code)
	}
	if res := doJSON(t, router, http.MethodPost, "/api/admin/mentor-assignments", `{"mentor_id":5,"student_id":`+u64(regUser.User.ID)+`}`, adminToken); res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("student-as-mentor assignment = %d, want 422", res.Code)
	}
	assignMentorRes := doJSON(t, router, http.MethodPost, "/api/admin/mentor-assignments", `{"mentor_id":3,"student_id":`+u64(regUser.User.ID)+`}`, adminToken)
	if assignMentorRes.Code != http.StatusCreated {
		t.Fatalf("mentor assignment = %d, body=%s", assignMentorRes.Code, assignMentorRes.Body.String())
	}
	if dupAssign := doJSON(t, router, http.MethodPost, "/api/admin/mentor-assignments", `{"mentor_id":3,"student_id":`+u64(regUser.User.ID)+`}`, adminToken); dupAssign.Code != http.StatusConflict {
		t.Fatalf("duplicate mentor assignment = %d, want 409", dupAssign.Code)
	}
	// Reassign to mentor 4 -> previous ends, new active created.
	reassignRes := doJSON(t, router, http.MethodPost, "/api/admin/mentor-assignments", `{"mentor_id":4,"student_id":`+u64(regUser.User.ID)+`}`, adminToken)
	if reassignRes.Code != http.StatusCreated {
		t.Fatalf("mentor reassignment = %d, body=%s", reassignRes.Code, reassignRes.Body.String())
	}
	var activeMappings int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM mentor_student_mapping WHERE student_id = ? AND status = 1", regUser.User.ID).Scan(&activeMappings); err != nil || activeMappings != 1 {
		t.Fatalf("active mentor mappings = %d, err = %v; want 1", activeMappings, err)
	}

	// Database transaction & rollback integrity: failed progress updates leave enrollment & log count unchanged.
	var logsBefore int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM certification_progress_logs WHERE enrollment_id = ?", assignedEnr.Enrollment.ID).Scan(&logsBefore); err != nil {
		t.Fatalf("count logs before: %v", err)
	}
	// First update of 0% fails (400) -> rollback leaves progress 0 and logs unchanged.
	if res := doJSON(t, router, http.MethodPut, "/api/certs/enrollments/"+u64(assignedEnr.Enrollment.ID)+"/progress", `{"progress_percent":0}`, taylorToken); res.Code != http.StatusBadRequest {
		t.Fatalf("0%% update = %d, want 400", res.Code)
	}
	var logsAfter int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM certification_progress_logs WHERE enrollment_id = ?", assignedEnr.Enrollment.ID).Scan(&logsAfter); err != nil || logsAfter != logsBefore {
		t.Fatalf("logs count changed after rollback: before=%d after=%d err=%v", logsBefore, logsAfter, err)
	}

	// Audit history endpoints return chronological logs and verification decisions.
	if res := doJSON(t, router, http.MethodGet, "/api/enrollments/2/verifications", "", caseyToken); res.Code != http.StatusOK {
		t.Fatalf("enrollment verifications = %d, body=%s", res.Code, res.Body.String())
	}
	if res := doJSON(t, router, http.MethodGet, "/api/verifications/history", "", morganToken); res.Code != http.StatusOK {
		t.Fatalf("mentor verification history = %d, body=%s", res.Code, res.Body.String())
	}
}

func loginAs(t *testing.T, router *gin.Engine, email, password string) string {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{"email": email, "password": password})
	res := doJSON(t, router, http.MethodPost, "/api/auth/login", string(payload), "")
	if res.Code != http.StatusOK {
		t.Fatalf("login %s failed: %d %s", email, res.Code, res.Body.String())
	}
	var out struct {
		Token string `json:"token"`
	}
	mustDecode(t, res.Body.Bytes(), &out)
	if out.Token == "" {
		t.Fatalf("empty token for %s", email)
	}
	return out.Token
}

func doJSON(t *testing.T, router *gin.Engine, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func mustDecode(t *testing.T, raw []byte, dst any) {
	t.Helper()
	if err := json.Unmarshal(raw, dst); err != nil {
		t.Fatalf("decode JSON %s: %v", string(raw), err)
	}
}

func u64(v uint64) string {
	return strconv.FormatUint(v, 10)
}
