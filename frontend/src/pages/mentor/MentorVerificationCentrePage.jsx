import { useCallback, useEffect, useState } from 'react';
import { verificationsApi } from '../../services/verificationsApi';
import { enrollmentsApi } from '../../services/enrollmentsApi';
import { useToast } from '../../context/ToastContext';
import {
  formatDateTime,
  getEnrollmentStatusBadge,
  getErrorMessage,
  safeExternalUrl,
} from '../../utils/formatters';
import { Card } from '../../components/ui/Card';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { ConfirmDialog, Modal } from '../../components/ui/Modal';
import { Alert, EmptyState } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import { TextareaField } from '../../components/ui/FormFields';
import { ShieldCheckIcon } from '../../components/ui/Icons';
import { ProofActions } from '../../components/ProofActions';

export function MentorVerificationCentrePage() {
  const toast = useToast();
  const [tab, setTab] = useState('pending');
  const [pendingItems, setPendingItems] = useState([]);
  const [historyItems, setHistoryItems] = useState([]);
  const [enrollmentDetails, setEnrollmentDetails] = useState({});
  const [progressLogsByEnrollment, setProgressLogsByEnrollment] = useState({});
  const [expandedLogsId, setExpandedLogsId] = useState(null);
  const [loadingLogsId, setLoadingLogsId] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const [approveTarget, setApproveTarget] = useState(null);
  const [rejectTarget, setRejectTarget] = useState(null);
  const [rejectReason, setRejectReason] = useState('');
  const [rejectError, setRejectError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const loadData = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const [pendingRes, historyRes] = await Promise.all([
        verificationsApi.pending(),
        verificationsApi.history(),
      ]);
      const pending = pendingRes.verifications || [];
      setPendingItems(pending);
      setHistoryItems(historyRes.verifications || []);

      if (pending.length > 0) {
        const uniqueEnrollmentIds = Array.from(new Set(pending.map((p) => p.enrollment_id)));
        const detailEntries = await Promise.all(
          uniqueEnrollmentIds.map(async (enrollmentId) => {
            try {
              const res = await enrollmentsApi.getById(enrollmentId);
              return [enrollmentId, res.enrollment];
            } catch {
              return [enrollmentId, null];
            }
          }),
        );
        setEnrollmentDetails(Object.fromEntries(detailEntries));
      } else {
        setEnrollmentDetails({});
      }
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to load verification submissions.'));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const handleApprove = async () => {
    if (!approveTarget || submitting) return;
    setSubmitting(true);
    try {
      await verificationsApi.approve(approveTarget.id);
      toast.success(`Approved proof for ${approveTarget.student_name}.`);
      setApproveTarget(null);
      await loadData();
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to approve verification.'));
    } finally {
      setSubmitting(false);
    }
  };

  const toggleProgressLogs = async (enrollmentId) => {
    if (expandedLogsId === enrollmentId) {
      setExpandedLogsId(null);
      return;
    }
    setExpandedLogsId(enrollmentId);
    if (progressLogsByEnrollment[enrollmentId]) return;
    setLoadingLogsId(enrollmentId);
    try {
      const res = await enrollmentsApi.progressHistory(enrollmentId);
      setProgressLogsByEnrollment((prev) => ({
        ...prev,
        [enrollmentId]: res.progress || [],
      }));
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to load enrollment progress logs.'));
    } finally {
      setLoadingLogsId(null);
    }
  };

  const handleReject = async (event) => {
    event.preventDefault();
    if (!rejectTarget || submitting) return;
    setRejectError('');
    const trimmed = rejectReason.trim();
    if (!trimmed) {
      setRejectError('A mandatory rejection reason is required.');
      return;
    }
    if (trimmed.length > 5000) {
      setRejectError('Rejection reason must be 5000 characters or fewer.');
      return;
    }

    setSubmitting(true);
    try {
      await verificationsApi.reject(rejectTarget.id, trimmed);
      toast.success(`Rejected submission for ${rejectTarget.student_name}.`);
      setRejectTarget(null);
      setRejectReason('');
      await loadData();
    } catch (err) {
      setRejectError(getErrorMessage(err, 'Unable to reject verification.'));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">
            Verification Centre
          </h1>
          <p className="mt-1 text-sm text-slate-500">
            Review submitted completion proofs, verify certificates, and audit decision history.
          </p>
        </div>

        <div className="inline-flex rounded-xl border border-slate-200 bg-white p-1 shadow-sm">
          <button
            type="button"
            onClick={() => setTab('pending')}
            className={`rounded-lg px-3.5 py-1.5 text-xs font-semibold transition ${
              tab === 'pending'
                ? 'bg-indigo-600 text-white'
                : 'text-slate-600 hover:text-slate-900'
            }`}
          >
            Pending ({pendingItems.length})
          </button>
          <button
            type="button"
            onClick={() => setTab('history')}
            className={`rounded-lg px-3.5 py-1.5 text-xs font-semibold transition ${
              tab === 'history'
                ? 'bg-indigo-600 text-white'
                : 'text-slate-600 hover:text-slate-900'
            }`}
          >
            History ({historyItems.length})
          </button>
        </div>
      </div>

      {error && (
        <Alert variant="error">
          <div className="flex items-center justify-between gap-4">
            <span>{error}</span>
            <Button size="sm" variant="secondary" onClick={loadData}>
              Retry
            </Button>
          </div>
        </Alert>
      )}

      {loading ? (
        <div className="flex min-h-[260px] items-center justify-center">
          <Spinner size="lg" />
        </div>
      ) : tab === 'pending' ? (
        pendingItems.length === 0 ? (
          <EmptyState
            icon={ShieldCheckIcon}
            title="No pending verification requests"
            description="All submitted completion proofs in your review scope have been processed."
          />
        ) : (
          <div className="space-y-4">
            {pendingItems.map((item) => {
              const enr = enrollmentDetails[item.enrollment_id];
              const safeUrl = safeExternalUrl(item.proof_url);
              return (
                <Card key={item.id}>
                  <div className="flex flex-col justify-between gap-4 lg:flex-row lg:items-center">
                    <div className="min-w-0 space-y-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge variant="warning">Pending Review</Badge>
                        {enr && (
                          <Badge variant="info">Progress: {enr.progress_percent}%</Badge>
                        )}
                        <span className="text-xs text-slate-500">
                          Submitted {formatDateTime(item.submitted_at)}
                        </span>
                      </div>
                      <div>
                        <h2 className="text-base font-semibold text-slate-900">
                          {enr?.certification?.title || `Enrollment #${item.enrollment_id}`}
                        </h2>
                        <p className="text-xs text-slate-500">
                          Student: <span className="font-semibold text-slate-700">{item.student_name}</span> (ID #{item.student_id})
                          {enr?.certification?.provider ? ` • Provider: ${enr.certification.provider}` : ''}
                        </p>
                      </div>
                      <div className="rounded-xl bg-slate-50 p-3 text-xs text-slate-700">
                        {safeUrl && (
                          <p className="break-all">
                            <span className="font-semibold">Proof URL: </span>
                            <a
                              href={safeUrl}
                              target="_blank"
                              rel="noopener noreferrer"
                              className="text-indigo-600 hover:underline"
                            >
                              {safeUrl} ↗
                            </a>
                          </p>
                        )}
                        {item.proof_reference && (
                          <p className={safeUrl ? 'mt-1' : ''}>
                            <span className="font-semibold">Certificate Reference: </span>
                            <span className="font-mono">{item.proof_reference}</span>
                          </p>
                        )}
                        <ProofActions verification={item} />
                      </div>
                    </div>

                    <div className="flex shrink-0 flex-wrap items-center gap-2">
                      <Button
                        variant="secondary"
                        size="sm"
                        onClick={() => toggleProgressLogs(item.enrollment_id)}
                      >
                        {expandedLogsId === item.enrollment_id ? 'Hide Logs' : 'Progress Logs'}
                      </Button>
                      <Button
                        variant="success"
                        onClick={() => setApproveTarget(item)}
                      >
                        Approve
                      </Button>
                      <Button
                        variant="danger"
                        onClick={() => {
                          setRejectReason('');
                          setRejectError('');
                          setRejectTarget(item);
                        }}
                      >
                        Reject
                      </Button>
                    </div>
                  </div>
                  {expandedLogsId === item.enrollment_id && (
                    <div className="mt-4 border-t border-slate-100 pt-3">
                      <h3 className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                        Progress History
                      </h3>
                      {loadingLogsId === item.enrollment_id ? (
                        <div className="py-3">
                          <Spinner size="sm" />
                        </div>
                      ) : (progressLogsByEnrollment[item.enrollment_id] || []).length === 0 ? (
                        <p className="mt-1 text-xs text-slate-500">No progress logs recorded.</p>
                      ) : (
                        <ol className="mt-2 space-y-2">
                          {(progressLogsByEnrollment[item.enrollment_id] || []).map((log) => (
                            <li
                              key={log.id}
                              className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-slate-50 px-3 py-2 text-xs"
                            >
                              <div>
                                <span className="font-semibold text-indigo-700">
                                  {log.progress_percent}%
                                </span>
                                {log.current_module && (
                                  <span className="ml-2 font-medium text-slate-800">
                                    {log.current_module}
                                  </span>
                                )}
                                {log.note && (
                                  <span className="ml-2 text-slate-600">— {log.note}</span>
                                )}
                              </div>
                              <span className="text-slate-400">
                                {formatDateTime(log.created_at)}
                              </span>
                            </li>
                          ))}
                        </ol>
                      )}
                    </div>
                  )}
                </Card>
              );
            })}
          </div>
        )
      ) : historyItems.length === 0 ? (
        <EmptyState
          icon={ShieldCheckIcon}
          title="No verification decisions yet"
          description="Approved and rejected verification records will appear here for auditing."
        />
      ) : (
        <Card padding="p-0" className="overflow-hidden">
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-left text-sm">
              <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-5 py-3.5">Student</th>
                  <th className="px-5 py-3.5">Certification</th>
                  <th className="px-5 py-3.5">Submitted Proof</th>
                  <th className="px-5 py-3.5">Decision</th>
                  <th className="px-5 py-3.5">Reviewer & Date</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 bg-white">
                {historyItems.map((item) => {
                  const badge = getEnrollmentStatusBadge(item.status);
                  const safeUrl = safeExternalUrl(item.proof_url);
                  return (
                    <tr key={item.id} className="align-top hover:bg-slate-50/70">
                      <td className="px-5 py-4">
                        <p className="font-semibold text-slate-900">{item.student_name}</p>
                        {item.student_email && (
                          <p className="text-xs text-slate-500">{item.student_email}</p>
                        )}
                      </td>
                      <td className="px-5 py-4">
                        <p className="font-medium text-slate-900">{item.certification_title}</p>
                        <p className="text-xs text-slate-500">{item.certification_provider}</p>
                      </td>
                      <td className="px-5 py-4 text-xs">
                        {safeUrl && (
                          <a
                            href={safeUrl}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="block max-w-xs truncate text-indigo-600 hover:underline"
                          >
                            {safeUrl} ↗
                          </a>
                        )}
                        {item.proof_reference && (
                          <span className="font-mono text-slate-700">{item.proof_reference}</span>
                        )}
                        <ProofActions verification={item} />
                      </td>
                      <td className="px-5 py-4">
                        <Badge variant={badge.variant}>{badge.label}</Badge>
                        {item.rejection_reason && (
                          <p className="mt-1.5 max-w-xs text-xs text-rose-700">
                            {item.rejection_reason}
                          </p>
                        )}
                      </td>
                      <td className="whitespace-nowrap px-5 py-4 text-xs text-slate-600">
                        <p className="font-medium text-slate-800">
                          {item.reviewer_name || (item.reviewer_id ? `Reviewer #${item.reviewer_id}` : '—')}
                        </p>
                        <p className="text-slate-500">{formatDateTime(item.decided_at)}</p>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </Card>
      )}

      <ConfirmDialog
        open={Boolean(approveTarget)}
        onClose={() => setApproveTarget(null)}
        onConfirm={handleApprove}
        loading={submitting}
        title="Approve verification submission?"
        message={`Approve completion proof from ${approveTarget?.student_name}? The enrollment will immediately be marked as verified and completed.`}
        confirmLabel="Approve"
        confirmVariant="primary"
      />

      <Modal
        open={Boolean(rejectTarget)}
        onClose={() => setRejectTarget(null)}
        title={`Reject Proof — ${rejectTarget?.student_name || ''}`}
        description="A clear rejection reason is required and will be shown to the student."
      >
        <form onSubmit={handleReject} className="space-y-4">
          {rejectError && <Alert variant="error">{rejectError}</Alert>}
          <TextareaField
            id="verification-reject-reason"
            label="Rejection reason"
            placeholder="e.g. Certificate URL is inaccessible or name does not match..."
            value={rejectReason}
            onChange={(e) => setRejectReason(e.target.value)}
            required
          />
          <div className="flex justify-end gap-2">
            <Button
              variant="secondary"
              onClick={() => setRejectTarget(null)}
              disabled={submitting}
            >
              Cancel
            </Button>
            <Button type="submit" variant="danger" loading={submitting}>
              {submitting ? 'Rejecting...' : 'Reject submission'}
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
