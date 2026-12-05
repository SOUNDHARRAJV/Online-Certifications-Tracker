import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { enrollmentsApi } from '../../services/enrollmentsApi';
import {
  formatDate,
  getEnrollmentStatusBadge,
  getErrorMessage,
} from '../../utils/formatters';
import { Card } from '../../components/ui/Card';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { Pagination } from '../../components/ui/Pagination';
import { Alert, EmptyState, ProgressBar } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import { AwardIcon } from '../../components/ui/Icons';

export function StudentCertificationsPage() {
  const [page, setPage] = useState(1);
  const [enrollments, setEnrollments] = useState([]);
  const [pagination, setPagination] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadEnrollments = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const data = await enrollmentsApi.listMine({ page, page_size: 10 });
      setEnrollments(data.enrollments || []);
      setPagination(data.pagination || null);
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to load your enrollments.'));
    } finally {
      setLoading(false);
    }
  }, [page]);

  useEffect(() => {
    loadEnrollments();
  }, [loadEnrollments]);

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">
            My Certifications
          </h1>
          <p className="mt-1 text-sm text-slate-500">
            Track your active learning enrollments, update progress, submit proof, and view verification outcomes.
          </p>
        </div>
        <Link
          to="/student/catalogue"
          className="inline-flex rounded-lg bg-indigo-600 px-4 py-2 text-sm font-semibold text-white hover:bg-indigo-700"
        >
          Browse Open Catalogue
        </Link>
      </div>

      {error && (
        <Alert variant="error">
          <div className="flex items-center justify-between gap-4">
            <span>{error}</span>
            <Button size="sm" variant="secondary" onClick={loadEnrollments}>
              Retry
            </Button>
          </div>
        </Alert>
      )}

      {loading ? (
        <div className="flex min-h-[260px] items-center justify-center">
          <Spinner size="lg" />
        </div>
      ) : enrollments.length === 0 ? (
        <EmptyState
          icon={AwardIcon}
          title="No enrollments yet"
          description="Browse the certification catalogue to enroll in a course."
          action={
            <Link
              to="/student/catalogue"
              className="inline-flex rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700"
            >
              Browse Catalogue
            </Link>
          }
        />
      ) : (
        <Card padding="p-0" className="overflow-hidden">
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-left text-sm">
              <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-5 py-3.5">Certification</th>
                  <th className="px-5 py-3.5">Enrolled</th>
                  <th className="px-5 py-3.5">Progress</th>
                  <th className="px-5 py-3.5">Status</th>
                  <th className="px-5 py-3.5">Completion</th>
                  <th className="px-5 py-3.5 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 bg-white">
                {enrollments.map((item) => {
                  const statusBadge = getEnrollmentStatusBadge(item.status);
                  const completionBadge = getEnrollmentStatusBadge(item.completion_status);
                  const ctaLabel =
                    item.status === 'enrolled'
                      ? 'Update Progress'
                      : item.status === 'rejected'
                        ? 'Review & Resubmit'
                        : item.status === 'verified' || item.status === 'submitted'
                          ? 'View Details & History'
                          : 'Progress & Proof';
                  return (
                    <tr key={item.id} className="hover:bg-slate-50/70">
                      <td className="px-5 py-4">
                        <Link
                          to={`/student/certifications/${item.id}`}
                          className="font-semibold text-slate-900 hover:text-indigo-600"
                        >
                          {item.certification?.title}
                        </Link>
                        <p className="mt-0.5 text-xs text-slate-500">
                          {item.certification?.provider}
                          {item.current_module ? ` • Module: ${item.current_module}` : ''}
                        </p>
                      </td>
                      <td className="whitespace-nowrap px-5 py-4 text-xs text-slate-600">
                        {formatDate(item.enrollment_date)}
                      </td>
                      <td className="min-w-[160px] px-5 py-4">
                        <ProgressBar value={item.progress_percent} showValue />
                      </td>
                      <td className="whitespace-nowrap px-5 py-4">
                        <Badge variant={statusBadge.variant}>{statusBadge.label}</Badge>
                      </td>
                      <td className="whitespace-nowrap px-5 py-4">
                        <Badge variant={completionBadge.variant}>{completionBadge.label}</Badge>
                      </td>
                      <td className="whitespace-nowrap px-5 py-4 text-right">
                        <Link
                          to={`/student/certifications/${item.id}`}
                          className="rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-indigo-700"
                        >
                          {ctaLabel}
                        </Link>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          <div className="px-5 pb-4">
            <Pagination pagination={pagination} onPageChange={setPage} />
          </div>
        </Card>
      )}
    </div>
  );
}
