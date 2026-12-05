import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { StudentDashboardPage } from '../pages/student/StudentDashboardPage';

const mocks = vi.hoisted(() => ({
  getStudentDashboard: vi.fn(),
}));

vi.mock('../services/enrollmentsApi', () => ({
  enrollmentsApi: { getStudentDashboard: mocks.getStudentDashboard },
}));

vi.mock('../context/AuthContext', () => ({
  useAuth: () => ({ user: { name: 'Casey Student' } }),
}));

describe('Student dashboard activity colors', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mocks.getStudentDashboard.mockResolvedValue({
      dashboard: { overall_progress: 100 },
      recent_activity: [
        {
          enrollment_id: 1,
          activity: 'progress',
          certification: 'Completed course',
          details: '100% progress',
          created_at: '2026-12-05T00:00:00Z',
        },
        {
          enrollment_id: 2,
          activity: 'progress',
          certification: 'In progress course',
          details: '45% progress',
          created_at: '2026-12-04T00:00:00Z',
        },
        {
          enrollment_id: 3,
          activity: 'verification_rejected',
          certification: 'Rejected course',
          details: 'Proof rejected',
          created_at: '2026-12-03T00:00:00Z',
        },
      ],
    });
  });

  it('uses green for completion, blue for progress, and red for rejection', async () => {
    render(
      <MemoryRouter>
        <StudentDashboardPage />
      </MemoryRouter>,
    );

    expect(await screen.findByText('progress', { selector: 'span.bg-emerald-100' }))
      .toHaveClass('text-emerald-800');
    expect(screen.getByText('progress', { selector: 'span.bg-sky-100' }))
      .toHaveClass('text-sky-800');
    expect(screen.getByText('verification rejected', { selector: 'span.bg-rose-100' }))
      .toHaveClass('text-rose-800');
  });
});
