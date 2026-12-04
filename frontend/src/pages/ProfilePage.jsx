import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { useToast } from '../context/ToastContext';
import { authApi } from '../services/authApi';
import { getErrorMessage } from '../utils/formatters';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { Alert } from '../components/ui/Feedback';
import { InputField } from '../components/ui/FormFields';

export function ProfilePage() {
  const { user, updateProfileName, logout } = useAuth();
  const toast = useToast();
  const navigate = useNavigate();

  const [name, setName] = useState(user?.name || '');
  const [profileSaving, setProfileSaving] = useState(false);
  const [profileError, setProfileError] = useState('');

  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [passwordSaving, setPasswordSaving] = useState(false);
  const [passwordError, setPasswordError] = useState('');

  const handleProfileSave = async (event) => {
    event.preventDefault();
    if (profileSaving) {
      return;
    }
    setProfileError('');
    const trimmed = name.trim();
    if (!trimmed || trimmed.length > 150) {
      setProfileError('Name must be between 1 and 150 characters.');
      return;
    }

    setProfileSaving(true);
    try {
      await updateProfileName(trimmed);
      toast.success('Profile updated successfully.');
    } catch (err) {
      setProfileError(getErrorMessage(err, 'Unable to update profile.'));
    } finally {
      setProfileSaving(false);
    }
  };

  const handlePasswordChange = async (event) => {
    event.preventDefault();
    if (passwordSaving) {
      return;
    }
    setPasswordError('');

    if (currentPassword.length < 8) {
      setPasswordError('Please enter your current password.');
      return;
    }
    if (newPassword.length < 8 || newPassword.length > 72) {
      setPasswordError('New password must be between 8 and 72 characters.');
      return;
    }
    if (newPassword !== confirmPassword) {
      setPasswordError('New password and confirmation do not match.');
      return;
    }

    setPasswordSaving(true);
    try {
      await authApi.changePassword({
        current_password: currentPassword,
        new_password: newPassword,
      });
      setCurrentPassword('');
      setNewPassword('');
      setConfirmPassword('');
      toast.success('Password updated successfully.');
    } catch (err) {
      setPasswordError(getErrorMessage(err, 'Unable to change password.'));
    } finally {
      setPasswordSaving(false);
    }
  };

  const handleLogout = () => {
    logout();
    navigate('/login', { replace: true });
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">Account Profile</h1>
          <p className="mt-1 text-sm text-slate-500">
            Manage your personal details, account status, and security credentials.
          </p>
        </div>
        <Button variant="secondary" onClick={handleLogout}>
          Sign out
        </Button>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <h2 className="text-base font-semibold text-slate-900">Personal & Account Details</h2>
          <p className="mt-1 text-xs text-slate-500">
            Role and account status are managed by platform administrators.
          </p>

          <dl className="mt-5 grid grid-cols-1 gap-4 rounded-xl bg-slate-50 p-4 text-sm sm:grid-cols-2">
            <div>
              <dt className="text-xs font-medium text-slate-500">Account ID</dt>
              <dd className="mt-1 font-mono text-slate-900">#{user?.id}</dd>
            </div>
            <div>
              <dt className="text-xs font-medium text-slate-500">Role</dt>
              <dd className="mt-1">
                <Badge variant="indigo" className="capitalize">
                  {user?.role}
                </Badge>
              </dd>
            </div>
            <div>
              <dt className="text-xs font-medium text-slate-500">Email</dt>
              <dd className="mt-1 break-all font-medium text-slate-900">{user?.email}</dd>
            </div>
            <div>
              <dt className="text-xs font-medium text-slate-500">Account Status</dt>
              <dd className="mt-1">
                <Badge variant={user?.status === 1 ? 'success' : 'danger'}>
                  {user?.status === 1 ? 'Active' : 'Deactivated'}
                </Badge>
              </dd>
            </div>
          </dl>

          <form onSubmit={handleProfileSave} className="mt-6 space-y-4">
            {profileError && <Alert variant="error">{profileError}</Alert>}
            <InputField
              id="profile-name"
              label="Full name"
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
            <div className="flex justify-end">
              <Button type="submit" loading={profileSaving}>
                {profileSaving ? 'Saving...' : 'Save changes'}
              </Button>
            </div>
          </form>
        </Card>

        <Card>
          <h2 className="text-base font-semibold text-slate-900">Change Password</h2>
          <p className="mt-1 text-xs text-slate-500">
            Update your password using your current credentials.
          </p>

          <form onSubmit={handlePasswordChange} className="mt-5 space-y-4">
            {passwordError && <Alert variant="error">{passwordError}</Alert>}
            <InputField
              id="current-password"
              label="Current password"
              type="password"
              autoComplete="current-password"
              value={currentPassword}
              onChange={(e) => setCurrentPassword(e.target.value)}
              required
            />
            <InputField
              id="new-password"
              label="New password"
              type="password"
              autoComplete="new-password"
              helper="Must be between 8 and 72 characters."
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              required
            />
            <InputField
              id="confirm-new-password"
              label="Confirm new password"
              type="password"
              autoComplete="new-password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              required
            />
            <div className="flex justify-end">
              <Button type="submit" loading={passwordSaving}>
                {passwordSaving ? 'Updating...' : 'Update password'}
              </Button>
            </div>
          </form>
        </Card>
      </div>
    </div>
  );
}
