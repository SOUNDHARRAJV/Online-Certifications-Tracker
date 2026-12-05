import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../../context/AuthContext';
import { enrollmentsApi } from '../../services/enrollmentsApi';
import { formatDateTime, getErrorMessage } from '../../utils/formatters';
import { Card, StatCard } from '../../components/ui/Card';
import { Button } from '../../components/ui/Button';
import { Alert, EmptyState, ProgressBar } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import {
  AwardIcon,
  BookOpenIcon,
  CheckCircleIcon,
  ClockIcon,
} from '../../components/ui/Icons';

function getActivityBadgeClass(activity, details) {
  if (activity === 'verification_approved') {
    return 'bg-emerald-100 text-emerald-800';
  }
  if (activity === 'verification_rejected') {
    return 'bg-rose-100 text-rose-800';
  }
  if (activity === 'progress') {
    return /^100(?:\.0+)?%\s+progress\b/i.test(details || '')
      ? 'bg-emerald-100 text-emerald-800'
      : 'bg-sky-100 text-sky-800';
  }
  return 'bg-slate-100 text-slate-700';
}

export function StudentDashboardPage() {
  const { user } = useAuth();
  const [dashboard, setDashboard] = useState(null);
  const [recentActivity, setRecentActivity] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadDashboard = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const data = await enrollmentsApi.getStudentDashboard();
      setDashboard(data.dashboard);
      setRecentActivity(data.recent_activity || []);
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to load your dashboard.'));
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

  const overallPercent = Math.round(dashboard?.overall_progress || 0);

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 rounded-2xl bg-gradient-to-r from-indigo-600 to-slate-900 p-6 text-white shadow-sm sm:flex-row sm:items-center">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-indigo-200">
            Student Learning Overview
          </p>
          <h1 className="mt-1 text-2xl font-bold tracking-tight">
            Welcome back, {user?.name}
          </h1>
          <p className="mt-1 text-sm text-indigo-100">
            Track your active certifications, log milestones, and submit completion proofs.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link
            to="/student/catalogue"
            className="rounded-lg bg-white px-4 py-2 text-sm font-semibold text-indigo-700 shadow-sm hover:bg-indigo-50"
          >
            Browse Catalogue
          </Link>
          <Link
            to="/student/certifications"
            className="rounded-lg border border-white/30 bg-white/10 px-4 py-2 text-sm font-semibold text-white hover:bg-white/20"
          >
            My Certifications
          </Link>
        </div>
      </div>

      {error && (
        <Alert variant="error" title="Could not load dashboard">
          <div className="flex items-center justify-between gap-4">
            <span>{error}</span>
            <Button size="sm" variant="secondary" onClick={loadDashboard}>
              Retry
            </Button>
          </div>
        </Alert>
      )}

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
        <StatCard
          label="Total Enrolled"
          value={dashboard?.total_enrolled ?? 0}
          icon={BookOpenIcon}
          accent="indigo"
        />
        <StatCard
          label="Active Certifications"
          value={dashboard?.active_certifications ?? 0}
          icon={AwardIcon}
          accent="sky"
        />
        <StatCard
          label="Completed"
          value={dashboard?.completed_certifications ?? 0}
          icon={CheckCircleIcon}
          accent="emerald"
        />
        <StatCard
          label="Pending Verifications"
          value={dashboard?.pending_verifications ?? 0}
          icon={ClockIcon}
          accent="amber"
        />
        <Card className="flex flex-col justify-between">
          <div>
            <p className="text-xs font-medium uppercase tracking-wide text-slate-500">
              Overall Progress
            </p>
            <p className="mt-2 text-2xl font-semibold text-slate-900">{overallPercent}%</p>
          </div>
          <div className="mt-3">
            <ProgressBar value={overallPercent} showValue={false} />
          </div>
        </Card>
      </div>

      <Card>
        <div className="flex items-center justify-between gap-4">
          <div>
            <h2 className="text-base font-semibold text-slate-900">Recent Activity</h2>
            <p className="mt-0.5 text-xs text-slate-500">
              Latest progress logs and verification updates across your enrollments.
            </p>
          </div>
          <Link
            to="/student/certifications"
            className="text-xs font-semibold text-indigo-600 hover:text-indigo-500"
          >
            View all enrollments →
          </Link>
        </div>

        <div className="mt-4">
          {recentActivity.length === 0 ? (
            <EmptyState
              icon={BookOpenIcon}
              title="No learning activity yet"
              description="Enroll in a certification from the catalogue and log your first progress milestone."
              action={
                <Link
                  to="/student/catalogue"
                  className="inline-flex rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700"
                >
                  Explore Certifications
                </Link>
              }
            />
          ) : (
            <ul className="divide-y divide-slate-100">
              {recentActivity.map((item, index) => (
                <li
                  key={`${item.enrollment_id}-${item.created_at}-${index}`}
                  className="flex flex-col justify-between gap-2 py-3.5 sm:flex-row sm:items-center"
                >
                  <div className="min-w-0">
                    <Link
                      to={`/student/certifications/${item.enrollment_id}`}
                      className="text-sm font-semibold text-slate-900 hover:text-indigo-600"
                    >
                      {item.certification}
                    </Link>
                    <p className="mt-0.5 text-xs text-slate-600">{item.details}</p>
                  </div>
                  <div className="flex shrink-0 items-center gap-3 text-xs text-slate-500">
                    <span
                      className={`rounded-full px-2.5 py-0.5 font-medium capitalize ${getActivityBadgeClass(item.activity, item.details)}`}
                    >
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
