import { useCallback, useEffect, useState } from 'react';
import { enrollmentsApi } from '../../services/enrollmentsApi';
import { certificationsApi } from '../../services/certificationsApi';
import { managementApi } from '../../services/managementApi';
import { useToast } from '../../context/ToastContext';
import {
  formatDate,
  formatDateTime,
  getEnrollmentStatusBadge,
  getErrorMessage,
} from '../../utils/formatters';
import { Card } from '../../components/ui/Card';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { Modal } from '../../components/ui/Modal';
import { Pagination } from '../../components/ui/Pagination';
import { Alert, EmptyState, ProgressBar } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import { InputField, SelectField, TextareaField } from '../../components/ui/FormFields';
import { AwardIcon } from '../../components/ui/Icons';

export function AdminEnrollmentsPage() {
  const toast = useToast();

  const [enrollments, setEnrollments] = useState([]);
  const [pagination, setPagination] = useState(null);
  const [students, setStudents] = useState([]);
  const [certifications, setCertifications] = useState([]);
  const [filters, setFilters] = useState({
    student_id: '',
    status: '',
    page: 1,
    page_size: 15,
  });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Assign modal state
  const [assignModalOpen, setAssignModalOpen] = useState(false);
  const [assignCertId, setAssignCertId] = useState('');
  const [assignStudentId, setAssignStudentId] = useState('');
  const [assignError, setAssignError] = useState('');
  const [assigning, setAssigning] = useState(false);

  // Override modal state
  const [overrideTarget, setOverrideTarget] = useState(null);
  const [overrideProgress, setOverrideProgress] = useState(0);
  const [overrideModule, setOverrideModule] = useState('');
  const [overrideReason, setOverrideReason] = useState('');
  const [overrideError, setOverrideError] = useState('');
  const [overriding, setOverriding] = useState(false);

  // Logs modal state
  const [logsTarget, setLogsTarget] = useState(null);
  const [logs, setLogs] = useState([]);
  const [logsLoading, setLogsLoading] = useState(false);

  const loadData = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const [enrRes, usersRes, certsRes] = await Promise.all([
        enrollmentsApi.adminList(filters),
        managementApi.listUsers({ role: 'student', page: 1, page_size: 100 }),
        certificationsApi.list({ status: 'active', page: 1, page_size: 100 }),
      ]);
      setEnrollments(enrRes.enrollments || []);
      setPagination(enrRes.pagination || null);
      setStudents((usersRes.users || []).filter((u) => u.status === 1));
      setCertifications(certsRes.certifications || []);
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to load enrollments.'));
    } finally {
      setLoading(false);
    }
  }, [filters]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const openOverrideModal = (enrollment) => {
    setOverrideTarget(enrollment);
    setOverrideProgress(enrollment.progress_percent ?? 0);
    setOverrideModule(enrollment.current_module || '');
    setOverrideReason('');
    setOverrideError('');
  };

  const handleOverrideSubmit = async (event) => {
    event.preventDefault();
    if (!overrideTarget || overriding) return;
    setOverrideError('');

    const numericProgress = Number(overrideProgress);
    const trimmedReason = overrideReason.trim();
    if (!Number.isInteger(numericProgress) || numericProgress < 0 || numericProgress > 100) {
      setOverrideError('Progress must be an integer between 0 and 100.');
      return;
    }
    if (!trimmedReason) {
      setOverrideError('An explicit override reason is required.');
      return;
    }

    setOverriding(true);
    try {
      await enrollmentsApi.adminOverrideProgress(overrideTarget.id, {
        progress_percent: numericProgress,
        current_module: overrideModule.trim(),
        completed_modules: overrideTarget.completed_modules || [],
        reason: trimmedReason,
      });
      toast.success('Progress override recorded in audit log.');
      setOverrideTarget(null);
      await loadData();
    } catch (err) {
      setOverrideError(getErrorMessage(err, 'Unable to apply progress override.'));
    } finally {
      setOverriding(false);
    }
  };

  const handleAssignSubmit = async (event) => {
    event.preventDefault();
    if (assigning) return;
    setAssignError('');
    if (!assignCertId || !assignStudentId) {
      setAssignError('Please select both a certification and an active student.');
      return;
    }
    setAssigning(true);
    try {
      await certificationsApi.assignStudent(assignCertId, assignStudentId);
      toast.success('Certification assigned to student.');
      setAssignModalOpen(false);
      setAssignCertId('');
      setAssignStudentId('');
      await loadData();
    } catch (err) {
      setAssignError(getErrorMessage(err, 'Unable to assign certification.'));
    } finally {
      setAssigning(false);
    }
  };

  const openLogsModal = async (enrollment) => {
    setLogsTarget(enrollment);
    setLogsLoading(true);
    try {
      const res = await enrollmentsApi.progressHistory(enrollment.id);
      setLogs(res.progress || []);
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to load progress history.'));
      setLogs([]);
    } finally {
      setLogsLoading(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">
            Enrollment Management
          </h1>
          <p className="mt-1 text-sm text-slate-500">
            Assign certifications to students, inspect progress history, and perform audited progress overrides.
          </p>
        </div>
        <Button onClick={() => { setAssignError(''); setAssignModalOpen(true); }}>
          + Assign Certification
        </Button>
      </div>

      <Card>
        <div className="grid gap-4 sm:grid-cols-2">
          <SelectField
            id="admin-enr-student"
            label="Filter by Student"
            value={filters.student_id}
            onChange={(e) => setFilters((p) => ({ ...p, student_id: e.target.value, page: 1 }))}
          >
            <option value="">All students</option>
            {students.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name} ({s.email})
              </option>
            ))}
          </SelectField>
          <SelectField
            id="admin-enr-status"
            label="Filter by Status"
            value={filters.status}
            onChange={(e) => setFilters((p) => ({ ...p, status: e.target.value, page: 1 }))}
          >
            <option value="">All statuses</option>
            <option value="enrolled">Enrolled</option>
            <option value="in_progress">In Progress</option>
            <option value="submitted">Submitted</option>
            <option value="verified">Verified</option>
            <option value="rejected">Rejected</option>
          </SelectField>
        </div>
      </Card>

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
      ) : enrollments.length === 0 ? (
        <EmptyState
          icon={AwardIcon}
          title="No active enrollments found"
          description="Assign a certification to a student or adjust your filters."
        />
      ) : (
        <Card padding="p-0" className="overflow-hidden">
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-left text-sm">
              <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-5 py-3.5">Student</th>
                  <th className="px-5 py-3.5">Certification</th>
                  <th className="px-5 py-3.5">Progress</th>
                  <th className="px-5 py-3.5">Status</th>
                  <th className="px-5 py-3.5">Enrolled</th>
                  <th className="px-5 py-3.5 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 bg-white">
                {enrollments.map((enr) => {
                  const badge = getEnrollmentStatusBadge(enr.status);
                  const canOverride = enr.status !== 'verified' && enr.status !== 'submitted';
                  return (
                    <tr key={enr.id} className="hover:bg-slate-50/70">
                      <td className="px-5 py-4">
                        <p className="font-semibold text-slate-900">
                          {enr.student_name || `Student #${enr.student_id}`}
                        </p>
                        {enr.student_email && (
                          <p className="text-xs text-slate-500">{enr.student_email}</p>
                        )}
                      </td>
                      <td className="px-5 py-4">
                        <p className="font-medium text-slate-900">{enr.certification?.title}</p>
                        <p className="text-xs text-slate-500">{enr.certification?.provider}</p>
                      </td>
                      <td className="min-w-[160px] px-5 py-4">
                        <ProgressBar value={enr.progress_percent} showValue />
                      </td>
                      <td className="whitespace-nowrap px-5 py-4">
                        <Badge variant={badge.variant}>{badge.label}</Badge>
                      </td>
                      <td className="whitespace-nowrap px-5 py-4 text-xs text-slate-600">
                        {formatDate(enr.enrollment_date)}
                      </td>
                      <td className="whitespace-nowrap px-5 py-4 text-right">
                        <div className="flex items-center justify-end gap-2">
                          <Button size="sm" variant="ghost" onClick={() => openLogsModal(enr)}>
                            Logs
                          </Button>
                          <Button
                            size="sm"
                            variant="secondary"
                            disabled={!canOverride}
                            title={
                              canOverride
                                ? 'Override progress with audit reason'
                                : 'Verified or submitted enrollments cannot be overridden'
                            }
                            onClick={() => openOverrideModal(enr)}
                          >
                            Override Progress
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
        open={assignModalOpen}
        onClose={() => setAssignModalOpen(false)}
        title="Assign Certification to Student"
        description="Works for any active certification, including those closed to student self-enrollment."
      >
        <form onSubmit={handleAssignSubmit} className="space-y-4">
          {assignError && <Alert variant="error">{assignError}</Alert>}
          <SelectField
            id="admin-assign-cert"
            label="Active Certification"
            value={assignCertId}
            onChange={(e) => setAssignCertId(e.target.value)}
            required
          >
            <option value="">Select a certification...</option>
            {certifications.map((c) => (
              <option key={c.id} value={c.id}>
                {c.title} ({c.enrollment_open === 1 ? 'Open' : 'Closed'})
              </option>
            ))}
          </SelectField>
          <SelectField
            id="admin-assign-student"
            label="Active Student"
            value={assignStudentId}
            onChange={(e) => setAssignStudentId(e.target.value)}
            required
          >
            <option value="">Select a student...</option>
            {students.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name} ({s.email})
              </option>
            ))}
          </SelectField>
          <div className="flex justify-end gap-2 border-t border-slate-100 pt-4">
            <Button variant="secondary" onClick={() => setAssignModalOpen(false)} disabled={assigning}>
              Cancel
            </Button>
            <Button type="submit" loading={assigning}>
              {assigning ? 'Assigning...' : 'Assign'}
            </Button>
          </div>
        </form>
      </Modal>

      <Modal
        open={Boolean(overrideTarget)}
        onClose={() => setOverrideTarget(null)}
        title={`Admin Progress Override — ${overrideTarget?.student_name || ''}`}
        description={`${overrideTarget?.certification?.title || ''} (Current: ${overrideTarget?.progress_percent ?? 0}%)`}
      >
        <form onSubmit={handleOverrideSubmit} className="space-y-4">
          {overrideError && <Alert variant="error">{overrideError}</Alert>}
          <InputField
            id="override-progress-percent"
            label="New Progress Percentage (0–100)"
            type="number"
            min={0}
            max={100}
            value={overrideProgress}
            onChange={(e) => setOverrideProgress(e.target.value)}
            required
          />
          <InputField
            id="override-current-module"
            label="Current Module (optional)"
            value={overrideModule}
            onChange={(e) => setOverrideModule(e.target.value)}
          />
          <TextareaField
            id="override-reason"
            label="Mandatory Override Reason"
            placeholder="Explain why progress is being adjusted..."
            value={overrideReason}
            onChange={(e) => setOverrideReason(e.target.value)}
            required
          />
          <div className="flex justify-end gap-2 border-t border-slate-100 pt-4">
            <Button variant="secondary" onClick={() => setOverrideTarget(null)} disabled={overriding}>
              Cancel
            </Button>
            <Button type="submit" loading={overriding}>
              {overriding ? 'Saving...' : 'Apply Override'}
            </Button>
          </div>
        </form>
      </Modal>

      <Modal
        open={Boolean(logsTarget)}
        onClose={() => setLogsTarget(null)}
        title={`Progress Logs — ${logsTarget?.certification?.title || ''}`}
        description={logsTarget?.student_name || ''}
        maxWidth="max-w-2xl"
      >
        {logsLoading ? (
          <div className="flex justify-center py-8">
            <Spinner />
          </div>
        ) : logs.length === 0 ? (
          <p className="text-sm text-slate-500">No progress updates recorded yet.</p>
        ) : (
          <ol className="max-h-96 space-y-3 overflow-y-auto pr-1">
            {logs.map((entry) => (
              <li key={entry.id} className="rounded-xl border border-slate-200 p-3 text-sm">
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <Badge variant={entry.progress_percent === 100 ? 'success' : 'info'}>
                      {entry.previous_progress !== undefined && entry.previous_progress !== null
                        ? `${entry.previous_progress}% → ${entry.progress_percent}%`
                        : `${entry.progress_percent}%`}
                    </Badge>
                    {entry.current_module && (
                      <span className="font-semibold text-slate-900">{entry.current_module}</span>
                    )}
                  </div>
                  <span className="text-xs text-slate-500">{formatDateTime(entry.created_at)}</span>
                </div>
                {entry.note && <p className="mt-1.5 text-xs text-slate-600">{entry.note}</p>}
              </li>
            ))}
          </ol>
        )}
      </Modal>
    </div>
  );
}
