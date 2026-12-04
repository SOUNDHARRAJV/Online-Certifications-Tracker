import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../../context/AuthContext';
import { managementApi } from '../../services/managementApi';
import { formatDateTime, getErrorMessage } from '../../utils/formatters';
import { Card, StatCard } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Alert, EmptyState } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import {
  AwardIcon,
  BookOpenIcon,
  CheckCircleIcon,
  ClockIcon,
  ShieldCheckIcon,
  UsersIcon,
} from '../../components/ui/Icons';

export function AdminDashboardPage() {
  const { user } = useAuth();
  const [dashboard, setDashboard] = useState(null);
  const [activity, setActivity] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadDashboard = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const data = await managementApi.adminDashboard();
      setDashboard(data.dashboard);
      setActivity(data.recent_activity || []);
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to load admin dashboard.'));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadDashboard();
  }, [loadDashboard]);

  if (loading) {
    return (
      <div className="flex min-h-[320px] items-center justify-center">
        <Spinner size="lg" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 rounded-2xl bg-gradient-to-r from-slate-900 via-indigo-950 to-indigo-900 p-6 text-white shadow-sm sm:flex-row sm:items-center">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-indigo-200">
            Platform Administration
          </p>
          <h1 className="mt-1 text-2xl font-bold tracking-tight">
            Admin Control Center
          </h1>
          <p className="mt-1 text-sm text-indigo-100">
            Signed in as {user?.name}. Manage certifications, user accounts, mentor allocations, and verifications.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link
            to="/admin/certifications"
            className="rounded-lg bg-white px-4 py-2 text-sm font-semibold text-indigo-800 shadow-sm hover:bg-indigo-50"
          >
            Manage Certifications
          </Link>
          <Link
            to="/admin/mentors"
            className="rounded-lg border border-white/30 bg-white/10 px-4 py-2 text-sm font-semibold text-white hover:bg-white/20"
          >
            Assign Mentors
          </Link>
        </div>
      </div>

      {error && (
        <Alert variant="error">
          <div className="flex items-center justify-between gap-4">
            <span>{error}</span>
            <Button size="sm" variant="secondary" onClick={loadDashboard}>
              Retry
            </Button>
          </div>
        </Alert>
      )}

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          label="Total Users"
          value={dashboard?.total_users ?? 0}
          helper={`${dashboard?.total_students ?? 0} students • ${dashboard?.total_mentors ?? 0} mentors`}
          icon={UsersIcon}
          accent="indigo"
        />
        <StatCard
          label="Total Students"
          value={dashboard?.total_students ?? 0}
          icon={UsersIcon}
          accent="sky"
        />
        <StatCard
          label="Total Mentors"
          value={dashboard?.total_mentors ?? 0}
          icon={ShieldCheckIcon}
          accent="slate"
        />
        <StatCard
          label="Certifications"
          value={dashboard?.total_certifications ?? 0}
          icon={AwardIcon}
          accent="indigo"
        />
        <StatCard
          label="Active Enrollments"
          value={dashboard?.active_enrollments ?? 0}
          icon={BookOpenIcon}
          accent="sky"
        />
        <StatCard
          label="Completed Certifications"
          value={dashboard?.completed_certifications ?? 0}
          icon={CheckCircleIcon}
          accent="emerald"
        />
        <StatCard
          label="Pending Verifications"
          value={dashboard?.pending_verification_requests ?? 0}
          icon={ClockIcon}
          accent="amber"
        />
      </div>

      <Card>
        <div className="flex items-center justify-between gap-4">
          <div>
            <h2 className="text-base font-semibold text-slate-900">
              Recent Platform Activity
            </h2>
            <p className="mt-0.5 text-xs text-slate-500">
              Latest enrollments, progress updates, and verification events across MySQL.
            </p>
          </div>
          <Link
            to="/admin/verifications"
            className="text-xs font-semibold text-indigo-600 hover:underline"
          >
            Verification queue →
          </Link>
        </div>

        <div className="mt-4">
          {activity.length === 0 ? (
            <EmptyState
              title="No platform activity yet"
              description="Student enrollments, progress updates, and verification events will appear here."
            />
          ) : (
            <ul className="divide-y divide-slate-100">
              {activity.map((item, idx) => (
                <li
                  key={`${item.user_name}-${item.created_at}-${idx}`}
                  className="flex flex-col justify-between gap-2 py-3.5 sm:flex-row sm:items-center"
                >
                  <div className="min-w-0">
                    <p className="text-sm font-semibold text-slate-900">
                      {item.user_name}{' '}
                      <span className="font-normal text-slate-500">on</span>{' '}
                      {item.certification}
                    </p>
                    <p className="mt-0.5 text-xs text-slate-600">{item.details}</p>
                  </div>
                  <div className="flex shrink-0 items-center gap-3 text-xs text-slate-500">
                    <span className="rounded-full bg-slate-100 px-2.5 py-0.5 font-medium capitalize text-slate-700">
                      {item.activity.replace(/_/g, ' ')}
                    </span>
                    <span>{formatDateTime(item.created_at)}</span>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>
      </Card>
    </div>
  );
}
