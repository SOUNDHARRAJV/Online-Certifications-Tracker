
import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { enrollmentsApi } from '../../services/enrollmentsApi';
import { useToast } from '../../context/ToastContext';
import {
  formatDate,
  getEnrollmentStatusBadge,
  getErrorMessage,
} from '../../utils/formatters';
import { Card } from '../../components/ui/Card';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { ConfirmDialog } from '../../components/ui/Modal';
import { Pagination } from '../../components/ui/Pagination';
import { Alert, EmptyState, ProgressBar } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import { AwardIcon } from '../../components/ui/Icons';

export function StudentCertificationsPage() {
  const toast = useToast();

  const [view, setView] = useState('active');
  const [page, setPage] = useState(1);
  const [enrollments, setEnrollments] = useState([]);
  const [pagination, setPagination] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [updatingId, setUpdatingId] = useState(null);
  const [withdrawTarget, setWithdrawTarget] = useState(null);

  const loadEnrollments = useCallback(async () => {
    setLoading(true);
    setError('');

    try {
      const fn =
        view === 'active'
          ? enrollmentsApi.listMine
          : enrollmentsApi.history;

      const data = await fn({ page, page_size: 10 });

      setEnrollments(data.enrollments || []);
      setPagination(data.pagination || null);
    } catch (err) {
      setError(
        getErrorMessage(err, 'Failed to load your enrollments.')
      );
    } finally {
      setLoading(false);
    }
  }, [view, page]);

  useEffect(() => {
    loadEnrollments();
  }, [loadEnrollments]);

  const handleStartLearning = async (enrollment) => {
    if (updatingId) return;

    setUpdatingId(enrollment.id);

    try {
      await enrollmentsApi.setStatus(enrollment.id, 'in_progress');

      toast.success(
        `Started "${enrollment.certification.title}".`
      );

      await loadEnrollments();
    } catch (err) {
      toast.error(
        getErrorMessage(err, 'Unable to update enrollment status.')
      );
    } finally {
      setUpdatingId(null);
    }
  };

  const handleWithdraw = async () => {
    if (!withdrawTarget || updatingId) return;

    setUpdatingId(withdrawTarget.id);

    try {
      await enrollmentsApi.setStatus(
        withdrawTarget.id,
        'withdrawn'
      );

      toast.success(
        `Withdrew from "${withdrawTarget.certification.title}".`
      );

      setWithdrawTarget(null);
      await loadEnrollments();
    } catch (err) {
      toast.error(
        getErrorMessage(err, 'Unable to withdraw from enrollment.')
      );
    } finally {
      setUpdatingId(null);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">
            My Certifications
          </h1>
          <p className="mt-1 text-sm text-slate-500">
            Track your active learning enrollments, progress, and verification history.
          </p>
        </div>

        <div className="inline-flex rounded-xl border border-slate-200 bg-white p-1 shadow-sm">
          <button
            type="button"
            onClick={() => {
              setView('active');
              setPage(1);
            }}
            className={`rounded-lg px-3.5 py-1.5 text-xs font-semibold transition ${
              view === 'active'
                ? 'bg-indigo-600 text-white'
                : 'text-slate-600 hover:text-slate-900'
            }`}
          >
            Active Enrollments
          </button>

          <button
            type="button"
            onClick={() => {
              setView('history');
              setPage(1);
            }}
            className={`rounded-lg px-3.5 py-1.5 text-xs font-semibold transition ${
              view === 'history'
                ? 'bg-indigo-600 text-white'
                : 'text-slate-600 hover:text-slate-900'
            }`}
          >
            All History
          </button>
        </div>
      </div>

      {error && (
        <Alert variant="error">
          <div className="flex items-center justify-between gap-4">
            <span>{error}</span>
            <Button
              size="sm"
              variant="secondary"
              onClick={loadEnrollments}
            >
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
          title={
            view === 'active'
              ? 'No active enrollments'
              : 'No enrollment history yet'
          }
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
                  const statusBadge =
                    getEnrollmentStatusBadge(item.status);

                  const completionBadge =
                    getEnrollmentStatusBadge(item.completion_status);

                  const canWithdraw =
                    item.active &&
                    (item.status === 'enrolled' ||
                      item.status === 'in_progress');

                  const progressComplete =
                    Number(item.progress_percent) >= 100;

                  const ctaLabel =
                    item.status === 'rejected'
                      ? 'Review & Resubmit'
                      : item.status === 'verified' ||
                          item.status === 'submitted'
                        ? 'View Details & History'
                        : progressComplete
                          ? 'View Progress'
                          : item.active
                            ? 'Continue learning'
                            : 'View details';

                  return (
                    <tr
                      key={item.id}
                      className="hover:bg-slate-50/70"
                    >
                      <td className="px-5 py-4">
                        <Link
                          to={`/student/certifications/${item.id}`}
                          className="font-semibold text-slate-900 hover:text-indigo-600"
                        >
                          {item.certification?.title}
                        </Link>

                        <p className="mt-0.5 text-xs text-slate-500">
                          {item.certification?.provider}
                          {item.current_module
                            ? ` · Module: ${item.current_module}`
                            : ''}
                        </p>
                      </td>

                      <td className="whitespace-nowrap px-5 py-4 text-xs text-slate-600">
                        {formatDate(item.enrollment_date)}
                      </td>

                      <td className="min-w-[160px] px-5 py-4">
                        <ProgressBar
                          value={item.progress_percent}
                          showValue
                        />
                      </td>

                      <td className="whitespace-nowrap px-5 py-4">
                        <Badge variant={statusBadge.variant}>
                          {statusBadge.label}
                        </Badge>
                      </td>

                      <td className="whitespace-nowrap px-5 py-4">
                        <Badge variant={completionBadge.variant}>
                          {completionBadge.label}
                        </Badge>
                      </td>

                      <td className="whitespace-nowrap px-5 py-4 text-right">
                        <div className="flex min-w-max items-center justify-end gap-2">
                          {item.active &&
                            item.status === 'enrolled' && (
                              <Button
                                size="sm"
                                variant="secondary"
                                loading={updatingId === item.id}
                                onClick={() =>
                                  handleStartLearning(item)
                                }
                              >
                                Start
                              </Button>
                            )}

                          <Link
                            to={`/student/certifications/${item.id}`}
                            className="inline-flex min-w-[9.5rem] shrink-0 items-center justify-center rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-indigo-700"
                          >
                            {ctaLabel}
                          </Link>

                          <div className="flex w-[5.5rem] shrink-0 justify-end">
                            {progressComplete ? (
                              <span className="inline-flex w-full items-center justify-center rounded-lg bg-emerald-50 px-2 py-1.5 text-xs font-medium text-emerald-700">
                                Completed
                              </span>
                            ) : canWithdraw ? (
                              <Button
                                size="sm"
                                variant="ghost"
                                className="w-full bg-rose-50 text-rose-600 hover:bg-rose-100 hover:text-rose-700"
                                onClick={() =>
                                  setWithdrawTarget(item)
                                }
                              >
                                Withdraw
                              </Button>
                            ) : (
                              <span
                                aria-hidden="true"
                                className="w-full"
                              />
                            )}
                          </div>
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
              onPageChange={setPage}
            />
          </div>
        </Card>
      )}

      <ConfirmDialog
        open={Boolean(withdrawTarget)}
        onClose={() => setWithdrawTarget(null)}
        onConfirm={handleWithdraw}
        loading={Boolean(updatingId)}
        title="Withdraw from certification?"
        message={`Are you sure you want to withdraw from "${withdrawTarget?.certification?.title}"? Your enrollment record will remain in history, and you can re-enroll later if needed.`}
        confirmLabel="Withdraw"
        confirmVariant="danger"
      />
    </div>
  );
}
