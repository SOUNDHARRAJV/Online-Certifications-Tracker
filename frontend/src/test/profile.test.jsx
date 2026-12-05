import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { ProfilePage } from '../pages/ProfilePage';

const mocks = vi.hoisted(() => ({
  updateProfileName: vi.fn(),
  logout: vi.fn(),
  changePassword: vi.fn(),
  toastSuccess: vi.fn(),
}));

vi.mock('../context/AuthContext', () => ({
  useAuth: () => ({
    user: {
      id: 1,
      name: 'Avery Admin',
      email: 'avery@example.test',
      role: 'admin',
      status: '1',
    },
    updateProfileName: mocks.updateProfileName,
    logout: mocks.logout,
  }),
}));

vi.mock('../context/ToastContext', () => ({
  useToast: () => ({ success: mocks.toastSuccess }),
}));

vi.mock('../services/authApi', () => ({
  authApi: { changePassword: mocks.changePassword },
}));

function renderProfilePage() {
  return render(
    <MemoryRouter>
      <ProfilePage />
    </MemoryRouter>,
  );
}

describe('Settings page', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('shows active status and opens profile editing only on request', async () => {
    mocks.updateProfileName.mockResolvedValue({});
    renderProfilePage();

    expect(screen.getByText('Active')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Save changes' })).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Edit profile' }));
    const dialog = screen.getByRole('dialog', { name: 'Edit profile' });
    fireEvent.change(screen.getByLabelText('Full name'), {
      target: { value: 'Avery Updated' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Save changes' }));

    await waitFor(() => {
      expect(mocks.updateProfileName).toHaveBeenCalledWith('Avery Updated');
      expect(dialog).not.toBeInTheDocument();
    });
  });

  it('opens password change in a modal and submits credentials', async () => {
    mocks.changePassword.mockResolvedValue({});
    renderProfilePage();

    fireEvent.click(screen.getByRole('button', { name: 'Change password' }));
    const dialog = screen.getByRole('dialog', { name: 'Change password' });
    fireEvent.change(screen.getByLabelText('Current password'), {
      target: { value: 'current-password' },
    });
    fireEvent.change(screen.getByLabelText('New password'), {
      target: { value: 'new-password' },
    });
    fireEvent.change(screen.getByLabelText('Confirm new password'), {
      target: { value: 'new-password' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Update password' }));

    await waitFor(() => {
      expect(mocks.changePassword).toHaveBeenCalledWith({
        current_password: 'current-password',
        new_password: 'new-password',
      });
      expect(dialog).not.toBeInTheDocument();
    });
  });
});
