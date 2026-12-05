import { describe, expect, it, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ToastProvider } from '../context/ToastContext';
import { AdminCertificationsPage } from '../pages/admin/AdminCertificationsPage';
import { AdminEnrollmentsPage } from '../pages/admin/AdminEnrollmentsPage';
import { StudentEnrollmentDetailPage } from '../pages/student/StudentEnrollmentDetailPage';
import { StudentCataloguePage } from '../pages/student/StudentCataloguePage';
import { MentorVerificationCentrePage } from '../pages/mentor/MentorVerificationCentrePage';
import { LoginPage } from '../pages/LoginPage';
import { AuthProvider } from '../context/AuthContext';
import { configureApiAuth } from '../services/api';

function jsonResponse(body, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('IECC Mandatory UI Workflows', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
    configureApiAuth({ getToken: () => 'test-jwt-token', onUnauthorized: null });
  });

  it('AdminCertificationsPage lists active/inactive certs and assigns a student', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementation((url, opts = {}) => {
      const target = String(url);
      if (target.includes('/certifications') && (!opts.method || opts.method === 'GET')) {
        return Promise.resolve(
          jsonResponse({
            certifications: [
              {
                id: 8,
                title: 'CompTIA Security+',
                description: 'Security fundamentals',
                provider: 'CompTIA',
                category: 'Cybersecurity',
                difficulty: 'intermediate',
                duration: 60,
                skills: ['Security'],
                enrollment_open: 0,
                status: 1,
                created_at: '2026-10-01T00:00:00Z',
              },
              {
                id: 9,
                title: 'Legacy Linux',
                description: 'Archived cert',
                provider: 'Linux Foundation',
                category: 'Systems',
                difficulty: 'advanced',
                duration: 80,
                skills: ['Linux'],
                enrollment_open: 0,
                status: 0,
                created_at: '2026-10-01T00:00:00Z',
              },
            ],
            pagination: { page: 1, page_size: 12, total: 2, total_pages: 1 },
          }),
        );
      }
      if (target.includes('/admin/users')) {
        return Promise.resolve(
          jsonResponse({
            users: [{ id: 5, name: 'Casey Student', email: 'casey@example.test', role: 'student', status: 1 }],
            pagination: { page: 1, page_size: 100, total: 1, total_pages: 1 },
          }),
        );
      }
      if (target.includes('/certs/8/enroll') && opts.method === 'POST') {
        return Promise.resolve(jsonResponse({ enrollment: { id: 10, student_id: 5 } }, 201));
      }
      return Promise.resolve(jsonResponse({}));
    });

    render(
      <ToastProvider>
        <MemoryRouter>
          <AdminCertificationsPage />
        </MemoryRouter>
      </ToastProvider>,
    );

    expect(await screen.findByText('CompTIA Security+')).toBeInTheDocument();
    expect(screen.getByText('Legacy Linux')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: /assign student/i }));
    const select = await screen.findByLabelText(/select active student/i);
    fireEvent.change(select, { target: { value: '5' } });
    fireEvent.click(screen.getByRole('button', { name: /assign certification/i }));

    await waitFor(() => {
      expect(fetchSpy).toHaveBeenCalledWith(
        expect.stringContaining('/certs/8/enroll'),
        expect.objectContaining({
          method: 'POST',
          body: JSON.stringify({ user_id: 5 }),
        }),
      );
    });
  });

  it('AdminEnrollmentsPage performs audited progress override with mandatory reason', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementation((url, opts = {}) => {
      const target = String(url);
      if (target.includes('/admin/enrollments/1/progress') && opts.method === 'PUT') {
        return Promise.resolve(jsonResponse({ progress: { id: 9, progress_percent: 40 } }));
      }
      if (target.includes('/admin/enrollments')) {
        return Promise.resolve(
          jsonResponse({
            enrollments: [
              {
                id: 1,
                student_id: 5,
                student_name: 'Casey Student',
                student_email: 'casey@example.test',
                certification: { id: 1, title: 'Google Data Analytics', provider: 'Google' },
                progress_percent: 70,
                current_module: 'Module 3',
                completed_modules: [],
                status: 'in_progress',
                enrollment_date: '2026-10-01T00:00:00Z',
                active: true,
              },
            ],
            pagination: { page: 1, page_size: 15, total: 1, total_pages: 1 },
          }),
        );
      }
      if (target.includes('/admin/users')) {
        return Promise.resolve(jsonResponse({ users: [] }));
      }
      if (target.includes('/certifications')) {
        return Promise.resolve(jsonResponse({ certifications: [] }));
      }
      return Promise.resolve(jsonResponse({}));
    });

    render(
      <ToastProvider>
        <MemoryRouter>
          <AdminEnrollmentsPage />
        </MemoryRouter>
      </ToastProvider>,
    );

    expect(await screen.findByText('Google Data Analytics')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /override progress/i }));

    const progressInput = await screen.findByLabelText(/new progress percentage/i);
    const reasonInput = screen.getByLabelText(/mandatory override reason/i);
    fireEvent.change(progressInput, { target: { value: '40' } });
    fireEvent.change(reasonInput, { target: { value: 'Corrected module mismatch' } });
    fireEvent.click(screen.getByRole('button', { name: /apply override/i }));

    await waitFor(() => {
      expect(fetchSpy).toHaveBeenCalledWith(
        expect.stringContaining('/admin/enrollments/1/progress'),
        expect.objectContaining({
          method: 'PUT',
          body: expect.stringContaining('Corrected module mismatch'),
        }),
      );
    });
  });

  it('StudentEnrollmentDetailPage unlocks proof at 100% in_progress and displays rejection reason for resubmission', async () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation((url) => {
      const target = String(url);
      if (target.endsWith('/enrollments/6')) {
        return Promise.resolve(
          jsonResponse({
            enrollment: {
              id: 6,
              student_id: 7,
              certification: {
                id: 6,
                title: 'Cisco CCNA',
                provider: 'Cisco',
                category: 'Networking',
                duration: 200,
              },
              progress_percent: 100,
              current_module: 'Network automation',
              completed_modules: ['IP connectivity', 'Network automation'],
              status: 'rejected',
              completion_status: 'rejected',
              enrollment_date: '2026-10-01T00:00:00Z',
              active: true,
            },
          }),
        );
      }
      if (target.endsWith('/enrollments/6/progress')) {
        return Promise.resolve(
          jsonResponse({
            progress: [
              {
                id: 1,
                enrollment_id: 6,
                previous_progress: 0,
                progress_percent: 40,
                current_module: 'IP connectivity',
                completed_modules: ['IP connectivity'],
                note: 'Routing done',
                created_by: 7,
                created_at: '2026-10-02T09:30:00Z',
              },
            ],
          }),
        );
      }
      if (target.endsWith('/enrollments/6/verifications')) {
        return Promise.resolve(
          jsonResponse({
            verifications: [
              {
                id: 3,
                enrollment_id: 6,
                student_id: 7,
                proof_url: 'https://certificates.example.test/quinn-ccna-v1',
                status: 'rejected',
                rejection_reason: 'Credential ID missing',
                submitted_at: '2026-10-08T10:00:00Z',
                decided_at: '2026-10-09T16:00:00Z',
                reviewer_name: 'Riley Mentor',
              },
            ],
          }),
        );
      }
      return Promise.resolve(jsonResponse({}));
    });

    render(
      <ToastProvider>
        <MemoryRouter initialEntries={['/student/certifications/6']}>
          <Routes>
            <Route path="/student/certifications/:id" element={<StudentEnrollmentDetailPage />} />
          </Routes>
        </MemoryRouter>
      </ToastProvider>,
    );

    expect(await screen.findByText('Cisco CCNA')).toBeInTheDocument();
    expect(screen.getAllByText('Credential ID missing').length).toBeGreaterThan(0);
    expect(screen.getByText('0% → 40%')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /submit for verification/i })).toBeInTheDocument();
  });

  it('MentorVerificationCentrePage expands progress logs and rejects with mandatory remark', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementation((url, opts = {}) => {
      const target = String(url);
      if (target.endsWith('/verifications/pending')) {
        return Promise.resolve(
          jsonResponse({
            verifications: [
              {
                id: 1,
                enrollment_id: 2,
                student_id: 5,
                student_name: 'Casey Student',
                proof_reference: 'proof/casey-ibm-data-science.pdf',
                status: 'pending',
                submitted_at: '2026-10-01T11:00:00Z',
              },
            ],
          }),
        );
      }
      if (target.endsWith('/verifications/history')) {
        return Promise.resolve(jsonResponse({ verifications: [] }));
      }
      if (target.endsWith('/enrollments/2')) {
        return Promise.resolve(
          jsonResponse({
            enrollment: {
              id: 2,
              progress_percent: 100,
              certification: { title: 'IBM Data Science', provider: 'IBM' },
            },
          }),
        );
      }
      if (target.endsWith('/enrollments/2/progress')) {
        return Promise.resolve(
          jsonResponse({
            progress: [
              {
                id: 4,
                progress_percent: 70,
                current_module: 'Machine learning',
                note: 'Finished ML module',
                created_at: '2026-09-20T11:00:00Z',
              },
            ],
          }),
        );
      }
      if (target.endsWith('/verifications/1/reject') && opts.method === 'POST') {
        return Promise.resolve(jsonResponse({ verification: { id: 1, status: 'rejected' } }));
      }
      return Promise.resolve(jsonResponse({}));
    });

    render(
      <ToastProvider>
        <MemoryRouter>
          <MentorVerificationCentrePage />
        </MemoryRouter>
      </ToastProvider>,
    );

    expect(await screen.findByText('IBM Data Science')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /progress logs/i }));
    expect(await screen.findByText(/Machine learning/i)).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: /^reject$/i }));
    const reasonBox = await screen.findByLabelText(/rejection reason/i);
    fireEvent.change(reasonBox, { target: { value: 'Missing official badge link' } });
    fireEvent.click(screen.getByRole('button', { name: /reject submission/i }));

    await waitFor(() => {
      expect(fetchSpy).toHaveBeenCalledWith(
        expect.stringContaining('/verifications/1/reject'),
        expect.objectContaining({
          method: 'POST',
          body: JSON.stringify({ reason: 'Missing official badge link' }),
        }),
      );
    });
  });

  it('LoginPage displays server 401 authentication failure cleanly', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      jsonResponse({ message: 'Invalid email or password' }, 401),
    );

    render(
      <ToastProvider>
        <AuthProvider>
          <MemoryRouter initialEntries={['/login']}>
            <Routes>
              <Route path="/login" element={<LoginPage />} />
            </Routes>
          </MemoryRouter>
        </AuthProvider>
      </ToastProvider>,
    );

    fireEvent.change(await screen.findByLabelText(/email address/i), {
      target: { value: 'casey.student@example.test' },
    });
    fireEvent.change(screen.getByLabelText(/password/i), {
      target: { value: 'wrongpassword' },
    });
    fireEvent.click(screen.getByRole('button', { name: /sign in/i }));

    expect(await screen.findByText('Invalid email or password')).toBeInTheDocument();
  });

  it('AdminEnrollmentsPage blocks empty override reason without calling backend', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementation((url) => {
      const target = String(url);
      if (target.includes('/admin/enrollments')) {
        return Promise.resolve(
          jsonResponse({
            enrollments: [
              {
                id: 1,
                student_id: 5,
                student_name: 'Casey Student',
                certification: { id: 1, title: 'Google Data Analytics', provider: 'Google' },
                progress_percent: 35,
                status: 'in_progress',
                enrollment_date: '2026-10-01T00:00:00Z',
                active: true,
              },
            ],
            pagination: { page: 1, page_size: 15, total: 1, total_pages: 1 },
          }),
        );
      }
      return Promise.resolve(jsonResponse({ users: [], certifications: [] }));
    });

    render(
      <ToastProvider>
        <MemoryRouter>
          <AdminEnrollmentsPage />
        </MemoryRouter>
      </ToastProvider>,
    );

    expect(await screen.findByText('Google Data Analytics')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /override progress/i }));
    const reasonInput = await screen.findByLabelText(/mandatory override reason/i);
    fireEvent.change(reasonInput, { target: { value: '   ' } });
    fireEvent.submit(reasonInput.closest('form'));

    expect(await screen.findByText(/explicit override reason is required/i)).toBeInTheDocument();
    expect(fetchSpy).not.toHaveBeenCalledWith(
      expect.stringContaining('/admin/enrollments/1/progress'),
      expect.anything(),
    );
  });

  it('StudentEnrollmentDetailPage blocks decreasing progress and invalid proof URLs client-side', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementation((url) => {
      const target = String(url);
      if (target.endsWith('/enrollments/1')) {
        return Promise.resolve(
          jsonResponse({
            enrollment: {
              id: 1,
              student_id: 5,
              certification: { id: 1, title: 'Google Data Analytics', provider: 'Google', category: 'Data', duration: 180 },
              progress_percent: 100,
              status: 'in_progress',
              enrollment_date: '2026-10-01T00:00:00Z',
              active: true,
            },
          }),
        );
      }
      return Promise.resolve(jsonResponse({ progress: [], verifications: [] }));
    });

    render(
      <ToastProvider>
        <MemoryRouter initialEntries={['/student/certifications/1']}>
          <Routes>
            <Route path="/student/certifications/:id" element={<StudentEnrollmentDetailPage />} />
          </Routes>
        </MemoryRouter>
      </ToastProvider>,
    );

    expect(await screen.findByText('Google Data Analytics')).toBeInTheDocument();
    const numInput = screen.getByLabelText(/completion percentage number/i);
    fireEvent.change(numInput, { target: { value: '50' } });
    fireEvent.submit(numInput.closest('form'));
    expect(await screen.findByText(/cannot decrease below your current 100%/i)).toBeInTheDocument();

    const proofInput = screen.getByLabelText(/certificate verification url/i);
    fireEvent.change(proofInput, { target: { value: 'javascript:alert(1)' } });
    fireEvent.submit(proofInput.closest('form'));
    expect(await screen.findByText(/valid http:\/\/ or https:\/\/ url/i)).toBeInTheDocument();

    expect(fetchSpy).not.toHaveBeenCalledWith(
      expect.stringContaining('/proof'),
      expect.anything(),
    );
  });

  it('StudentEnrollmentDetailPage highlights Latest vs Previous history updates, supports PDF upload, and enforces verified read-only state', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementation((url, opts = {}) => {
      const target = String(url);
      if (target.endsWith('/enrollments/10')) {
        return Promise.resolve(
          jsonResponse({
            enrollment: {
              id: 10,
              student_id: 5,
              certification: { id: 1, title: 'NPTEL Python', provider: 'NPTEL', category: 'CS', duration: 45 },
              progress_percent: 100,
              status: 'in_progress',
              enrollment_date: '2026-10-01T00:00:00Z',
              active: true,
            },
          }),
        );
      }
      if (target.endsWith('/enrollments/10/progress')) {
        return Promise.resolve(
          jsonResponse({
            progress: [
              { id: 1, previous_progress: 0, progress_percent: 30, current_module: 'Week 1', note: 'Started', created_at: '2026-10-01T10:00:00Z' },
              { id: 2, previous_progress: 30, progress_percent: 100, current_module: 'Final Exam', note: 'Passed', created_at: '2026-10-05T10:00:00Z' },
            ],
          }),
        );
      }
      if (target.endsWith('/enrollments/10/verifications')) {
        return Promise.resolve(jsonResponse({ verifications: [] }));
      }
      if (target.endsWith('/enrollments/10/proof') && opts.method === 'POST') {
        return Promise.resolve(jsonResponse({ verification: { id: 9, status: 'pending', proof_file: 'proof_enr10_abc.pdf' } }, 201));
      }
      if (target.endsWith('/enrollments/11')) {
        return Promise.resolve(
          jsonResponse({
            enrollment: {
              id: 11,
              student_id: 5,
              certification: { id: 2, title: 'AWS Cloud Practitioner', provider: 'AWS', category: 'Cloud', duration: 40 },
              progress_percent: 100,
              status: 'verified',
              completion_status: 'completed',
              enrollment_date: '2026-10-01T00:00:00Z',
              active: true,
            },
          }),
        );
      }
      return Promise.resolve(jsonResponse({ progress: [], verifications: [] }));
    });

    const { unmount } = render(
      <ToastProvider>
        <MemoryRouter initialEntries={['/student/certifications/10']}>
          <Routes>
            <Route path="/student/certifications/:id" element={<StudentEnrollmentDetailPage />} />
          </Routes>
        </MemoryRouter>
      </ToastProvider>,
    );

    expect(await screen.findByText('NPTEL Python')).toBeInTheDocument();
    expect(screen.getByText('Previous Update')).toBeInTheDocument();
    expect(screen.getByText('Latest Update')).toBeInTheDocument();

    const fileInput = screen.getByLabelText(/certificate file/i);
    const badFile = new File(['bad'], 'malware.exe', { type: 'application/x-msdownload' });
    fireEvent.change(fileInput, { target: { files: [badFile] } });
    expect(await screen.findByText(/must be a pdf, jpg, or png/i)).toBeInTheDocument();

    const validPdf = new File(['%PDF-1.4'], 'cert.pdf', { type: 'application/pdf' });
    fireEvent.change(fileInput, { target: { files: [validPdf] } });
    fireEvent.click(screen.getByRole('button', { name: /submit for verification/i }));

    await waitFor(() => {
      const proofCall = fetchSpy.mock.calls.find(([u, o]) => String(u).endsWith('/enrollments/10/proof') && o?.method === 'POST');
      expect(proofCall).toBeTruthy();
      expect(proofCall[1].body).toBeInstanceOf(FormData);
    });
    unmount();

    render(
      <ToastProvider>
        <MemoryRouter initialEntries={['/student/certifications/11']}>
          <Routes>
            <Route path="/student/certifications/:id" element={<StudentEnrollmentDetailPage />} />
          </Routes>
        </MemoryRouter>
      </ToastProvider>,
    );

    expect(await screen.findByText('AWS Cloud Practitioner')).toBeInTheDocument();
    expect(screen.getByText(/verified and completed/i)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /save progress update/i })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /submit for verification/i })).not.toBeInTheDocument();
  });

  it('StudentCataloguePage allows self-enrollment in open certifications', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementation((url, opts = {}) => {
      const target = String(url);
      if (target.includes('/certifications')) {
        return Promise.resolve(
          jsonResponse({
            certifications: [
              {
                id: 7,
                title: 'NPTEL Algorithms',
                description: 'Algorithms in Python',
                provider: 'NPTEL',
                category: 'CS',
                difficulty: 'intermediate',
                duration: 45,
                skills: ['Python'],
                enrollment_open: 1,
                status: 1,
              },
            ],
            pagination: { page: 1, page_size: 9, total: 1, total_pages: 1 },
          }),
        );
      }
      if (target.includes('/enrollments/me')) {
        return Promise.resolve(jsonResponse({ enrollments: [] }));
      }
      if (target.endsWith('/enrollments') && opts.method === 'POST') {
        return Promise.resolve(jsonResponse({ enrollment: { id: 25, student_id: 5 } }, 201));
      }
      return Promise.resolve(jsonResponse({}));
    });

    render(
      <ToastProvider>
        <MemoryRouter initialEntries={['/student/catalogue']}>
          <Routes>
            <Route path="/student/catalogue" element={<StudentCataloguePage />} />
            <Route path="/student/certifications/:id" element={<div>Enrollment Detail</div>} />
          </Routes>
        </MemoryRouter>
      </ToastProvider>,
    );

    expect(await screen.findByText('NPTEL Algorithms')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /^enroll$/i }));

    await waitFor(() => {
      expect(fetchSpy).toHaveBeenCalledWith(
        expect.stringContaining('/enrollments'),
        expect.objectContaining({
          method: 'POST',
          body: JSON.stringify({ certification_id: 7 }),
        }),
      );
    });
  });

  it('MentorVerificationCentrePage previews uploaded proof and approves submission', async () => {
    globalThis.URL.createObjectURL = vi.fn(() => 'blob:mock-proof-url');
    globalThis.URL.revokeObjectURL = vi.fn();

    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementation((url, opts = {}) => {
      const target = String(url);
      if (target.endsWith('/verifications/pending')) {
        return Promise.resolve(
          jsonResponse({
            verifications: [
              {
                id: 12,
                enrollment_id: 2,
                student_id: 5,
                student_name: 'Casey Student',
                proof_file: 'proof_enr2_abc.pdf',
                proof_file_url: '/api/verifications/12/proof',
                status: 'pending',
                submitted_at: '2026-10-01T11:00:00Z',
              },
            ],
          }),
        );
      }
      if (target.endsWith('/verifications/history')) {
        return Promise.resolve(jsonResponse({ verifications: [] }));
      }
      if (target.endsWith('/enrollments/2')) {
        return Promise.resolve(jsonResponse({ enrollment: { id: 2, progress_percent: 100, certification: { title: 'IBM Data Science', provider: 'IBM' } } }));
      }
      if (target.endsWith('/verifications/12/proof')) {
        return Promise.resolve(
          new Response(new Blob(['%PDF-1.4'], { type: 'application/pdf' }), {
            status: 200,
            headers: {
              'Content-Type': 'application/pdf',
              'Content-Disposition': 'inline; filename="proof_enr2_abc.pdf"',
            },
          }),
        );
      }
      if (target.endsWith('/verifications/12/approve') && opts.method === 'POST') {
        return Promise.resolve(jsonResponse({ verification: { id: 12, status: 'approved' } }));
      }
      return Promise.resolve(jsonResponse({}));
    });

    render(
      <ToastProvider>
        <MemoryRouter>
          <MentorVerificationCentrePage />
        </MemoryRouter>
      </ToastProvider>,
    );

    expect(await screen.findByText('IBM Data Science')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /preview proof/i }));
    expect(await screen.findByTitle('Certificate Proof PDF')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /^close$/i }));

    fireEvent.click(screen.getByRole('button', { name: /^approve$/i }));
    const confirmBtn = await screen.findAllByRole('button', { name: /^approve$/i });
    fireEvent.click(confirmBtn[confirmBtn.length - 1]);

    await waitFor(() => {
      expect(fetchSpy).toHaveBeenCalledWith(
        expect.stringContaining('/verifications/12/approve'),
        expect.objectContaining({ method: 'POST' }),
      );
    });
  });
});
