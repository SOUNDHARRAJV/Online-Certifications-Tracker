import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, within } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { StudentCertificationsPage } from '../pages/student/StudentCertificationsPage';

const mocks = vi.hoisted(() => ({
  listMine: vi.fn(),
  history: vi.fn(),
  toastSuccess: vi.fn(),
  toastError: vi.fn(),
}));

vi.mock('../services/enrollmentsApi', () => ({
  enrollmentsApi: {
    listMine: mocks.listMine,
    history: mocks.history,
    setStatus: vi.fn(),
  },
}));

vi.mock('../context/ToastContext', () => ({
  useToast: () => ({ success: mocks.toastSuccess, error: mocks.toastError }),
}));

const enrollments = [
  {
    id: 1,
    certification: { title: 'Active course', provider: 'AWS' },
    enrollment_date: '2026-12-05T00:00:00Z',
    progress_percent: 25,
    status: 'in_progress',
    completion_status: 'pending',
    active: true,
  },
  {
    id: 2,
    certification: { title: 'Submitted course', provider: 'IBM' },
    enrollment_date: '2026-12-05T00:00:00Z',
    progress_percent: 100,
    status: 'submitted',
    completion_status: 'pending',
    active: true,
  },
];

describe('Student certifications actions', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mocks.listMine.mockResolvedValue({ enrollments, pagination: null });
  });

  it('keeps actions aligned when withdraw is unavailable and marks completed progress', async () => {
    render(
      <MemoryRouter>
        <StudentCertificationsPage />
      </MemoryRouter>,
    );

    const activeRow = await screen.findByRole('row', { name: /Active course/ });
    const submittedRow = screen.getByRole('row', { name: /Submitted course/ });
    const activeActions = within(activeRow).getByRole('link', { name: 'Continue learning' });
    const submittedActions = within(submittedRow).getByRole('link', { name: 'View Details & History' });
    const withdrawButton = within(activeRow).getByRole('button', { name: 'Withdraw' });

    expect(activeActions).toHaveClass('min-w-[9.5rem]');
    expect(withdrawButton).toHaveClass('bg-rose-50');
    expect(within(submittedRow).queryByRole('button', { name: 'Withdraw' })).not.toBeInTheDocument();
    expect(activeActions.parentElement.firstElementChild).toBe(activeActions);
    expect(submittedActions.parentElement.firstElementChild).toBe(submittedActions);
    expect(within(submittedRow).getByText('Completed')).toBeInTheDocument();
  });
});
