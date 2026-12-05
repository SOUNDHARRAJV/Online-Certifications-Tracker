import { useCallback, useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { managementApi } from '../../services/managementApi';
import { enrollmentsApi } from '../../services/enrollmentsApi';
import { verificationsApi } from '../../services/verificationsApi';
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
import { Alert, EmptyState, ProgressBar } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import { TextareaField } from '../../components/ui/FormFields';
import { ProofActions } from '../../components/ProofActions';

export function MentorStudentDetailPage() {
  const { id } = useParams();
  const toast = useToast();

  const [studentData, setStudentData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Enrollment progress modal state
  const [progressModalEnrollment, setProgressModalEnrollment] = useState(null);
  const [progressHistory, setProgressHistory] = useState([]);
  const [progressLoading, setProgressLoading] = useState(false);

  // Verification quick review state
  const [approveTarget, setApproveTarget] = useState(null);
  const [rejectTarget, setRejectTarget] = useState(null);
  const [rejectReason, setRejectReason] = useState('');
  const [decisionBusy, setDecisionBusy] = useState(false);

  const loadStudent = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const data = await managementApi.mentorStudent(id);
      setStudentData(data.student);
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to load assigned student details.'));
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    loadStudent();
  }, [loadStudent]);

  const openEnrollmentHistory = async (enrollment) => {
    setProgressModalEnrollment(enrollment);
    setProgressLoading(true);
    try {
      const res = await enrollmentsApi.progressHistory(enrollment.id);
      setProgressHistory(res.progress || []);
    } catch (err) {
      toast.error(getErrorMessage(err, 'Failed to load learning history.'));
      setProgressHistory([]);
    } finally {
      setProgressLoading(false);
    }
  };

  const handleApprove = async () => {
    if (!approveTarget || decisionBusy) return;
    setDecisionBusy(true);
    try {
      await verificationsApi.approve(approveTarget.id);
      toast.success('Verification approved.');
      setApproveTarget(null);
      await loadStudent();
    } catch (err) {
      toast.error(getErrorMessage(err, 'Failed to approve submission.'));
    } finally {
      setDecisionBusy(false);
    }
  };

  const handleReject = async (event) => {
    event.preventDefault();
    if (!rejectTarget || decisionBusy) return;
    const trimmed = rejectReason.trim();
    if (!trimmed) {
      toast.error('A rejection reason is required.');
      return;
    }
    setDecisionBusy(true);
    try {
      await verificationsApi.reject(rejectTarget.id, trimmed);
      toast.success('Verification rejected with feedback.');
      setRejectTarget(null);
      setRejectReason('');
      await loadStudent();
    } catch (err) {
      toast.error(getErrorMessage(err, 'Failed to reject submission.'));
    } finally {
      setDecisionBusy(false);
    }
  };

  if (loading) {
    return (
      <div className="flex min-h-[320px] items-center justify-center">
        <Spinner size="lg" />
      </div>
    );
  }

  if (error || !studentData) {
    return (
      <div className="space-y-4">
        <Link to="/mentor/students" className="text-sm font-medium text-indigo-600 hover:underline">
          ← Back to Assigned Students
        </Link>
        <Alert variant="error">{error || 'Assigned student not found.'}</Alert>
      </div>
    );
  }

  const {
    student,
    active_enrollments: enrollments = [],
    recent_activity: activity = [],
    verification_history: verifications = [],
  } = studentData;

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
        <div>
          <Link to="/mentor/students" className="text-xs font-semibold text-indigo-600 hover:underline">
            ← Back to Assigned Students
          </Link>
          <h1 className="mt-1 text-2xl font-bold tracking-tight text-slate-900">
            {student.name}
          </h1>
          <p className="mt-0.5 text-sm text-slate-500">{student.email}</p>
        </div>
        <Badge variant="indigo" className="self-start capitalize">
          {student.role}
        </Badge>
      </div>

      <Card>
        <h2 className="text-base font-semibold text-slate-900">Enrolled Certifications</h2>
        <p className="mt-0.5 text-xs text-slate-500">
          Inspect current progress and full milestone history for each enrollment.
        </p>

        <div className="mt-4">
          {enrollments.length === 0 ? (
            <EmptyState
              title="No active enrollments"
              description="This student does not currently have active certification enrollments."
            />
          ) : (
            <div className="space-y-3">
              {enrollments.map((enr) => {
                const badge = getEnrollmentStatusBadge(enr.status);
                return (
                  <div
                    key={enr.id}
                    className="flex flex-col justify-between gap-4 rounded-xl border border-slate-200 p-4 sm:flex-row sm:items-center"
                  >
                    <div className="min-w-0 flex-1 space-y-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="font-semibold text-slate-900">
                          {enr.certification}
                        </span>
                        <Badge variant={badge.variant}>{badge.label}</Badge>
                      </div>
                      <ProgressBar value={enr.progress_percent} showValue />
                      <p className="text-xs text-slate-500">
                        Last updated {formatDateTime(enr.updated_at)}
                        {enr.verified_at ? ` • Verified ${formatDateTime(enr.verified_at)}` : ''}
                      </p>
                    </div>
                    <Button
                      size="sm"
                      variant="secondary"
                      onClick={() => openEnrollmentHistory(enr)}
                    >
                      Learning history
                    </Button>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </Card>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <h2 className="text-base font-semibold text-slate-900">Recent Learning Updates</h2>
          <div className="mt-4">
            {activity.length === 0 ? (
              <p className="text-sm text-slate-500">No progress updates logged yet.</p>
            ) : (
              <ul className="divide-y divide-slate-100">
                {activity.map((item, idx) => (
                  <li key={`${item.enrollment_id}-${idx}`} className="py-3 text-sm">
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-semibold text-slate-900">{item.certification}</span>
                      <Badge variant="info">{item.progress_percent}%</Badge>
                    </div>
                    {item.note && <p className="mt-1 text-xs text-slate-600">{item.note}</p>}
                    <p className="mt-1 text-xs text-slate-400">
                      {formatDateTime(item.created_at)}
                    </p>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </Card>

        <Card>
          <h2 className="text-base font-semibold text-slate-900">
            Proof & Verification History
          </h2>
          <div className="mt-4">
            {verifications.length === 0 ? (
              <p className="text-sm text-slate-500">No proof submissions yet.</p>
            ) : (
              <ul className="space-y-3">
                {verifications.map((ver) => {
                  const badge = getEnrollmentStatusBadge(ver.status);
                  const safeUrl = safeExternalUrl(ver.proof_url);
                  return (
                    <li
                      key={ver.id}
                      className="rounded-xl border border-slate-200 bg-slate-50/70 p-3.5 text-xs"
                    >
                      <div className="flex items-center justify-between gap-2">
                        <Badge variant={badge.variant}>{badge.label}</Badge>
                        <span className="text-slate-500">
                          {formatDateTime(ver.submitted_at)}
                        </span>
                      </div>
                      {safeUrl && (
                        <p className="mt-2 break-all">
                          <span className="font-semibold text-slate-700">Proof URL: </span>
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
                      {ver.proof_reference && (
                        <p className="mt-1 text-slate-700">
                          <span className="font-semibold">Reference: </span>
                          <span className="font-mono">{ver.proof_reference}</span>
                        </p>
                      )}
                      <ProofActions verification={ver} />
                      {ver.rejection_reason && (
                        <p className="mt-2 text-rose-700">
                          <span className="font-semibold">Rejection reason: </span>
                          {ver.rejection_reason}
                        </p>
                      )}
                      {ver.status === 'pending' && (
                        <div className="mt-3 flex gap-2">
                          <Button
                            size="sm"
                            variant="success"
                            onClick={() => setApproveTarget(ver)}
                          >
                            Approve
                          </Button>
                          <Button
                            size="sm"
                            variant="danger"
                            onClick={() => {
                              setRejectReason('');
                              setRejectTarget(ver);
                            }}
                          >
                            Reject
                          </Button>
                        </div>
                      )}
                    </li>
                  );
                })}
              </ul>
            )}
          </div>
        </Card>
      </div>

      <Modal
        open={Boolean(progressModalEnrollment)}
        onClose={() => setProgressModalEnrollment(null)}
        title={`Learning History — ${progressModalEnrollment?.certification || ''}`}
        maxWidth="max-w-2xl"
      >
        {progressLoading ? (
          <div className="flex justify-center py-8">
            <Spinner />
          </div>
        ) : progressHistory.length === 0 ? (
          <p className="text-sm text-slate-500">No milestone records recorded yet.</p>
        ) : (
          <ol className="max-h-96 space-y-3 overflow-y-auto pr-1">
            {progressHistory.map((item) => (
              <li key={item.id} className="rounded-xl border border-slate-200 p-3 text-sm">
                <div className="flex items-center justify-between gap-2">
                  <Badge variant={item.progress_percent === 100 ? 'success' : 'info'}>
                    {item.progress_percent}%
                  </Badge>
                  <span className="text-xs text-slate-500">
                    {formatDateTime(item.created_at)}
                  </span>
                </div>
                {item.current_module && (
                  <p className="mt-1 font-medium text-slate-900">
                    Module: {item.current_module}
                  </p>
                )}
                {item.note && <p className="mt-1 text-xs text-slate-600">{item.note}</p>}
              </li>
            ))}
          </ol>
        )}
      </Modal>

      <ConfirmDialog
        open={Boolean(approveTarget)}
        onClose={() => setApproveTarget(null)}
        onConfirm={handleApprove}
        loading={decisionBusy}
        title="Approve certification proof?"
        message="This will mark the student's certification enrollment as verified and completed."
        confirmLabel="Approve proof"
        confirmVariant="primary"
      />

      <Modal
        open={Boolean(rejectTarget)}
        onClose={() => setRejectTarget(null)}
        title="Reject Completion Proof"
        description="Provide clear feedback so the student can correct and resubmit their proof."
      >
        <form onSubmit={handleReject} className="space-y-4">
          <TextareaField
            id="student-detail-reject-reason"
            label="Mandatory rejection reason"
            placeholder="Explain what is missing or invalid..."
            value={rejectReason}
            onChange={(e) => setRejectReason(e.target.value)}
            required
          />
          <div className="flex justify-end gap-2">
            <Button
              variant="secondary"
              onClick={() => setRejectTarget(null)}
              disabled={decisionBusy}
            >
              Cancel
            </Button>
            <Button type="submit" variant="danger" loading={decisionBusy}>
              Reject submission
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
