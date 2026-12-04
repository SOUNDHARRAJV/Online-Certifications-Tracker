import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../../context/AuthContext';
import { managementApi } from '../../services/managementApi';
import { formatDateTime, getErrorMessage } from '../../utils/formatters';
import { Card, StatCard } from '../../components/ui/Card';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { Alert, EmptyState } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import {
  CheckCircleIcon,
  ClockIcon,
  ShieldCheckIcon,
  UsersIcon,
} from '../../components/ui/Icons';

export function MentorDashboardPage() {
  const { user } = useAuth();
  const [dashboard, setDashboard] = useState(null);
  const [recentProgress, setRecentProgress] = useState([]);
  const [attentionStudents, setAttentionStudents] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadDashboard = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const data = await managementApi.mentorDashboard();
      setDashboard(data.dashboard);
      setRecentProgress(data.recent_student_progress || []);
      setAttentionStudents(data.students_requiring_attention || []);
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to load mentor dashboard.'));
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
      <div className="flex flex-col justify-between gap-4 rounded-2xl bg-gradient-to-r from-slate-900 to-indigo-800 p-6 text-white shadow-sm sm:flex-row sm:items-center">
        <div>
          <p className="text-xs font-semibold uppercase tracking-wider text-indigo-200">
            Mentor Workspace
          </p>
          <h1 className="mt-1 text-2xl font-bold tracking-tight">
            Welcome, {user?.name}
          </h1>
          <p className="mt-1 text-sm text-indigo-100">
            Monitor assigned students, review learning progress, and verify submitted certificates.
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link
            to="/mentor/verifications"
            className="rounded-lg bg-white px-4 py-2 text-sm font-semibold text-indigo-700 shadow-sm hover:bg-indigo-50"
          >
            Verification Centre
          </Link>
          <Link
            to="/mentor/students"
            className="rounded-lg border border-white/30 bg-white/10 px-4 py-2 text-sm font-semibold text-white hover:bg-white/20"
          >
            Assigned Students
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
          label="Assigned Students"
          value={dashboard?.total_assigned_students ?? 0}
          icon={UsersIcon}
          accent="indigo"
        />
        <StatCard
          label="Active Students"
          value={dashboard?.active_students ?? 0}
          icon={ShieldCheckIcon}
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
          value={dashboard?.pending_verifications ?? 0}
          icon={ClockIcon}
          accent="amber"
        />
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <div className="flex items-center justify-between gap-4">
            <div>
              <h2 className="text-base font-semibold text-slate-900">
                Students Needing Attention
              </h2>
              <p className="mt-0.5 text-xs text-slate-500">
                Pending proof submissions or enrollments inactive for 14+ days.
              </p>
            </div>
            <Link
              to="/mentor/verifications"
              className="text-xs font-semibold text-indigo-600 hover:underline"
            >
              Review queue →
            </Link>
          </div>
          <div className="mt-4">
            {attentionStudents.length === 0 ? (
              <EmptyState
                title="All assigned students are on track"
                description="No pending reviews or stalled enrollments require attention right now."
              />
            ) : (
              <ul className="divide-y divide-slate-100">
                {attentionStudents.map((item) => (
                  <li
                    key={item.student.id}
                    className="flex items-center justify-between gap-3 py-3"
                  >
                    <div className="min-w-0">
                      <Link
                        to={`/mentor/students/${item.student.id}`}
                        className="text-sm font-semibold text-slate-900 hover:text-indigo-600"
                      >
                        {item.student.name}
                      </Link>
                      <p className="truncate text-xs text-slate-500">{item.student.email}</p>
                    </div>
                    <div className="flex shrink-0 items-center gap-2">
                      <Badge variant="warning">
                        {item.active_enrollment_count} active
                      </Badge>
                      <Link
                        to={`/mentor/students/${item.student.id}`}
                        className="rounded-lg border border-slate-200 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                      >
                        Inspect
                      </Link>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </Card>

        <Card>
          <div className="flex items-center justify-between gap-4">
            <div>
              <h2 className="text-base font-semibold text-slate-900">
                Recent Student Activity
              </h2>
              <p className="mt-0.5 text-xs text-slate-500">
                Latest progress milestones logged by your assigned students.
              </p>
            </div>
            <Link
              to="/mentor/students"
              className="text-xs font-semibold text-indigo-600 hover:underline"
            >
              All students →
            </Link>
          </div>
          <div className="mt-4">
            {recentProgress.length === 0 ? (
              <EmptyState
                title="No recent student updates"
                description="Activity will appear here as your assigned students update their progress."
              />
            ) : (
              <ul className="divide-y divide-slate-100">
                {recentProgress.map((act, index) => (
                  <li
                    key={`${act.enrollment_id}-${act.created_at}-${index}`}
                    className="flex flex-col justify-between gap-1 py-3 sm:flex-row sm:items-center"
                  >
                    <div className="min-w-0">
                      <Link
                        to={`/mentor/students/${act.student_id}`}
                        className="text-sm font-semibold text-slate-900 hover:text-indigo-600"
                      >
                        {act.student_name}
                      </Link>
                      <p className="truncate text-xs text-slate-600">
                        {act.certification} — {act.progress_percent}%
                        {act.note ? ` (${act.note})` : ''}
                      </p>
                    </div>
                    <span className="shrink-0 text-xs text-slate-500">
                      {formatDateTime(act.created_at)}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </Card>
      </div>
    </div>
  );
}
