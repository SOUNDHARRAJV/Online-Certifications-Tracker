import { useCallback, useEffect, useState } from 'react';
import { useAuth } from '../../context/AuthContext';
import { managementApi } from '../../services/managementApi';
import { useToast } from '../../context/ToastContext';
import { formatDate, getErrorMessage } from '../../utils/formatters';
import { Card } from '../../components/ui/Card';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { ConfirmDialog, Modal } from '../../components/ui/Modal';
import { Pagination } from '../../components/ui/Pagination';
import { Alert, EmptyState } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import { InputField, SelectField } from '../../components/ui/FormFields';
import { UsersIcon } from '../../components/ui/Icons';

export function AdminUsersPage() {
  const { user: currentUser } = useAuth();
  const toast = useToast();

  const [users, setUsers] = useState([]);
  const [pagination, setPagination] = useState(null);
  const [searchInput, setSearchInput] = useState('');
  const [filters, setFilters] = useState({
    search: '',
    role: '',
    page: 1,
    page_size: 15,
  });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const [detailTarget, setDetailTarget] = useState(null);
  const [statusTarget, setStatusTarget] = useState(null);
  const [roleTarget, setRoleTarget] = useState(null);
  const [selectedRole, setSelectedRole] = useState('student');
  const [actionBusy, setActionBusy] = useState(false);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setFilters((prev) =>
        prev.search === searchInput.trim()
          ? prev
          : { ...prev, search: searchInput.trim(), page: 1 },
      );
    }, 300);
    return () => window.clearTimeout(timer);
  }, [searchInput]);

  const loadUsers = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const data = await managementApi.listUsers(filters);
      setUsers(data.users || []);
      setPagination(data.pagination || null);
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to load users.'));
    } finally {
      setLoading(false);
    }
  }, [filters]);

  useEffect(() => {
    loadUsers();
  }, [loadUsers]);

  const handleViewUser = async (userItem) => {
    setDetailTarget(userItem);
    try {
      const res = await managementApi.getUser(userItem.id);
      if (res.user) {
        setDetailTarget(res.user);
      }
    } catch (err) {
      toast.error(getErrorMessage(err, 'Could not refresh user details.'));
    }
  };

  const handleToggleStatus = async () => {
    if (!statusTarget || actionBusy) return;
    const nextStatus = statusTarget.status === 1 ? 0 : 1;
    setActionBusy(true);
    try {
      await managementApi.setUserStatus(statusTarget.id, nextStatus);
      toast.success(
        nextStatus === 1
          ? `Activated ${statusTarget.name}.`
          : `Deactivated ${statusTarget.name}.`,
      );
      setStatusTarget(null);
      await loadUsers();
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to change account status.'));
    } finally {
      setActionBusy(false);
    }
  };

  const handleRoleUpdate = async (event) => {
    event.preventDefault();
    if (!roleTarget || actionBusy) return;
    setActionBusy(true);
    try {
      await managementApi.setUserRole(roleTarget.id, selectedRole);
      toast.success(`Updated ${roleTarget.name}'s role to ${selectedRole}.`);
      setRoleTarget(null);
      await loadUsers();
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to change user role.'));
    } finally {
      setActionBusy(false);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">
          User Administration
        </h1>
        <p className="mt-1 text-sm text-slate-500">
          Search accounts, inspect roles, activate/deactivate users, and manage permissions safely.
        </p>
      </div>

      <Card>
        <div className="grid gap-4 sm:grid-cols-2">
          <InputField
            id="admin-user-search"
            label="Search name or email"
            type="search"
            placeholder="Search users..."
            value={searchInput}
            onChange={(e) => setSearchInput(e.target.value)}
          />
          <SelectField
            id="admin-user-role"
            label="Filter by role"
            value={filters.role}
            onChange={(e) => setFilters((p) => ({ ...p, role: e.target.value, page: 1 }))}
          >
            <option value="">All roles</option>
            <option value="student">Student</option>
            <option value="mentor">Mentor</option>
            <option value="admin">Admin</option>
          </SelectField>
        </div>
      </Card>

      {error && (
        <Alert variant="error">
          <div className="flex items-center justify-between gap-4">
            <span>{error}</span>
            <Button size="sm" variant="secondary" onClick={loadUsers}>
              Retry
            </Button>
          </div>
        </Alert>
      )}

      {loading ? (
        <div className="flex min-h-[260px] items-center justify-center">
          <Spinner size="lg" />
        </div>
      ) : users.length === 0 ? (
        <EmptyState
          icon={UsersIcon}
          title="No users match your filters"
          description="Try clearing your search or selecting a different role."
        />
      ) : (
        <Card padding="p-0" className="overflow-hidden">
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-left text-sm">
              <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-5 py-3.5">User</th>
                  <th className="px-5 py-3.5">Role</th>
                  <th className="px-5 py-3.5">Status</th>
                  <th className="px-5 py-3.5">Created</th>
                  <th className="px-5 py-3.5 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 bg-white">
                {users.map((item) => {
                  const isSelf = item.id === currentUser?.id;
                  const roleVariant =
                    item.role === 'admin'
                      ? 'indigo'
                      : item.role === 'mentor'
                        ? 'info'
                        : 'success';
                  return (
                    <tr key={item.id} className="hover:bg-slate-50/70">
                      <td className="px-5 py-4">
                        <div className="flex items-center gap-2">
                          <span className="font-semibold text-slate-900">{item.name}</span>
                          {isSelf && <Badge variant="neutral">You</Badge>}
                        </div>
                        <p className="text-xs text-slate-500">{item.email}</p>
                      </td>
                      <td className="whitespace-nowrap px-5 py-4">
                        <Badge variant={roleVariant} className="capitalize">
                          {item.role}
                        </Badge>
                      </td>
                      <td className="whitespace-nowrap px-5 py-4">
                        <Badge variant={item.status === 1 ? 'success' : 'danger'}>
                          {item.status === 1 ? 'Active' : 'Deactivated'}
                        </Badge>
                      </td>
                      <td className="whitespace-nowrap px-5 py-4 text-xs text-slate-600">
                        {formatDate(item.created_at)}
                      </td>
                      <td className="whitespace-nowrap px-5 py-4 text-right">
                        <div className="flex items-center justify-end gap-2">
                          <Button size="sm" variant="ghost" onClick={() => handleViewUser(item)}>
                            Details
                          </Button>
                          <Button
                            size="sm"
                            variant="secondary"
                            disabled={isSelf}
                            title={isSelf ? 'You cannot change your own role' : 'Change user role'}
                            onClick={() => {
                              setRoleTarget(item);
                              setSelectedRole(item.role);
                            }}
                          >
                            Role
                          </Button>
                          <Button
                            size="sm"
                            variant={item.status === 1 ? 'danger' : 'success'}
                            disabled={isSelf && item.status === 1}
                            title={isSelf ? 'You cannot deactivate your own account' : ''}
                            onClick={() => setStatusTarget(item)}
                          >
                            {item.status === 1 ? 'Deactivate' : 'Activate'}
                          </Button>
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          <div className="px-5 pb-4">
            <Pagination
              pagination={pagination}
              onPageChange={(page) => setFilters((p) => ({ ...p, page }))}
            />
          </div>
        </Card>
      )}

      <Modal
        open={Boolean(detailTarget)}
        onClose={() => setDetailTarget(null)}
        title={detailTarget?.name || 'User Details'}
        description={detailTarget?.email}
      >
        {detailTarget && (
          <dl className="grid grid-cols-2 gap-4 rounded-xl bg-slate-50 p-4 text-sm">
            <div>
              <dt className="text-xs text-slate-500">User ID</dt>
              <dd className="mt-0.5 font-mono font-semibold text-slate-900">#{detailTarget.id}</dd>
            </div>
            <div>
              <dt className="text-xs text-slate-500">Role</dt>
              <dd className="mt-0.5 capitalize font-semibold text-slate-900">{detailTarget.role}</dd>
            </div>
            <div>
              <dt className="text-xs text-slate-500">Status</dt>
              <dd className="mt-0.5">
                <Badge variant={detailTarget.status === 1 ? 'success' : 'danger'}>
                  {detailTarget.status === 1 ? 'Active' : 'Deactivated'}
                </Badge>
              </dd>
            </div>
            <div>
              <dt className="text-xs text-slate-500">Created</dt>
              <dd className="mt-0.5 text-slate-900">{formatDate(detailTarget.created_at)}</dd>
            </div>
          </dl>
        )}
      </Modal>

      <ConfirmDialog
        open={Boolean(statusTarget)}
        onClose={() => setStatusTarget(null)}
        onConfirm={handleToggleStatus}
        loading={actionBusy}
        title={statusTarget?.status === 1 ? 'Deactivate user account?' : 'Activate user account?'}
        message={
          statusTarget?.status === 1
            ? `Deactivating ${statusTarget?.name} immediately blocks their active JWT tokens from further requests.`
            : `Activating ${statusTarget?.name} restores their ability to sign in.`
        }
        confirmLabel={statusTarget?.status === 1 ? 'Deactivate' : 'Activate'}
        confirmVariant={statusTarget?.status === 1 ? 'danger' : 'primary'}
      />

      <Modal
        open={Boolean(roleTarget)}
        onClose={() => setRoleTarget(null)}
        title={`Change Role — ${roleTarget?.name || ''}`}
        description="End active mentor assignments before changing a mentor or student role. The last active admin cannot be demoted."
      >
        <form onSubmit={handleRoleUpdate} className="space-y-4">
          <SelectField
            id="manage-user-role-select"
            label="Role"
            value={selectedRole}
            onChange={(e) => setSelectedRole(e.target.value)}
          >
            <option value="student">Student</option>
            <option value="mentor">Mentor</option>
            <option value="admin">Admin</option>
          </SelectField>
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setRoleTarget(null)} disabled={actionBusy}>
              Cancel
            </Button>
            <Button type="submit" loading={actionBusy}>
              Update role
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
