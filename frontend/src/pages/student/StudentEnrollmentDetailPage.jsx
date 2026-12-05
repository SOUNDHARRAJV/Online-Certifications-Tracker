import { useCallback, useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { enrollmentsApi } from '../../services/enrollmentsApi';
import { useToast } from '../../context/ToastContext';
import {
  formatDate,
  formatDateTime,
  getEnrollmentStatusBadge,
  getErrorMessage,
  safeExternalUrl,
} from '../../utils/formatters';
import { Card } from '../../components/ui/Card';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { Alert, EmptyState, ProgressBar } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import { InputField, TextareaField } from '../../components/ui/FormFields';
import { ProofActions } from '../../components/ProofActions';

const MAX_PROOF_FILE_BYTES = 5 * 1024 * 1024;
const ALLOWED_PROOF_TYPES = new Set(['application/pdf', 'image/jpeg', 'image/png']);
const ALLOWED_PROOF_EXTENSIONS = ['.pdf', '.jpg', '.jpeg', '.png'];

export function StudentEnrollmentDetailPage() {
  const { id } = useParams();
  const toast = useToast();

  const [enrollment, setEnrollment] = useState(null);
  const [history, setHistory] = useState([]);
  const [verifications, setVerifications] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Progress form state
  const [progressPercent, setProgressPercent] = useState(0);
  const [currentModule, setCurrentModule] = useState('');
  const [completedModules, setCompletedModules] = useState([]);
  const [newModuleInput, setNewModuleInput] = useState('');
  const [note, setNote] = useState('');
  const [savingProgress, setSavingProgress] = useState(false);
  const [progressError, setProgressError] = useState('');

  // Proof submission state
  const [proofUrl, setProofUrl] = useState('');
  const [proofReference, setProofReference] = useState('');
  const [proofFile, setProofFile] = useState(null);
  const [submittingProof, setSubmittingProof] = useState(false);
  const [proofError, setProofError] = useState('');

  const loadAll = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const [enrRes, histRes, verRes] = await Promise.all([
        enrollmentsApi.getById(id),
        enrollmentsApi.progressHistory(id),
        enrollmentsApi.listVerifications(id),
      ]);
      const enr = enrRes.enrollment;
      setEnrollment(enr);
      setProgressPercent(enr.progress_percent ?? 0);
      setCurrentModule(enr.current_module || '');
      setCompletedModules(enr.completed_modules || []);
      setHistory(histRes.progress || []);
      setVerifications(verRes.verifications || []);
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to load enrollment details.'));
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    loadAll();
  }, [loadAll]);

  const handleAddModule = () => {
    const trimmed = newModuleInput.trim();
    if (!trimmed) return;
    if (trimmed.length > 255) {
      setProgressError('Module name must be 255 characters or fewer.');
      return;
    }
    if (!completedModules.includes(trimmed)) {
      setCompletedModules((prev) => [...prev, trimmed]);
    }
    setNewModuleInput('');
  };

  const handleRemoveModule = (mod) => {
    setCompletedModules((prev) => prev.filter((item) => item !== mod));
  };

  const handleProgressSubmit = async (event) => {
    event.preventDefault();
    if (savingProgress || !enrollment) return;
    setProgressError('');

    const numericProgress = Number(progressPercent);
    if (!Number.isInteger(numericProgress) || numericProgress < 0 || numericProgress > 100) {
      setProgressError('Progress percentage must be an integer between 0 and 100.');
      return;
    }
    if (enrollment.status === 'enrolled' && numericProgress <= 0) {
      setProgressError('Your first progress update must be greater than 0%.');
      return;
    }
    if (numericProgress < enrollment.progress_percent) {
      setProgressError(
        `Progress cannot decrease below your current ${enrollment.progress_percent}%.`,
      );
      return;
    }

    setSavingProgress(true);
    try {
      await enrollmentsApi.updateProgress(enrollment.id, {
        progress_percent: numericProgress,
        current_module: currentModule.trim(),
        completed_modules: completedModules,
        note: note.trim(),
      });
      setNote('');
      toast.success('Learning progress saved!');
      await loadAll();
    } catch (err) {
      setProgressError(getErrorMessage(err, 'Failed to update progress.'));
    } finally {
      setSavingProgress(false);
    }
  };

  const handleProofFileChange = (event) => {
    setProofError('');
    const selected = event.target.files?.[0] || null;
    if (!selected) {
      setProofFile(null);
      return;
    }
    const lowerName = selected.name.toLowerCase();
    const hasValidExt = ALLOWED_PROOF_EXTENSIONS.some((ext) => lowerName.endsWith(ext));
    if (!hasValidExt || (selected.type && !ALLOWED_PROOF_TYPES.has(selected.type))) {
      setProofFile(null);
      event.target.value = '';
      setProofError('Certificate file must be a PDF, JPG, or PNG.');
      return;
    }
    if (selected.size <= 0 || selected.size > MAX_PROOF_FILE_BYTES) {
      setProofFile(null);
      event.target.value = '';
      setProofError('Certificate file must be between 1 byte and 5 MB.');
      return;
    }
    setProofFile(selected);
  };

  const handleProofSubmit = async (event) => {
    event.preventDefault();
    if (submittingProof || !enrollment) return;
    setProofError('');

    const trimmedUrl = proofUrl.trim();
    const trimmedRef = proofReference.trim();
    if (!proofFile && !trimmedUrl && !trimmedRef) {
      setProofError('Upload a PDF/JPG/PNG certificate file or provide a verification URL or reference.');
      return;
    }
    if (trimmedUrl && !safeExternalUrl(trimmedUrl)) {
      setProofError('Proof URL must be a valid http:// or https:// URL.');
      return;
    }

    setSubmittingProof(true);
    try {
      if (proofFile) {
        const formData = new FormData();
        formData.append('file', proofFile);
        if (trimmedUrl) formData.append('proof_url', trimmedUrl);
        if (trimmedRef) formData.append('proof_reference', trimmedRef);
        await enrollmentsApi.submitProof(enrollment.id, formData);
      } else {
        await enrollmentsApi.submitProof(enrollment.id, {
          proof_url: trimmedUrl,
          proof_reference: trimmedRef,
        });
      }
      setProofUrl('');
      setProofReference('');
      setProofFile(null);
      toast.success('Completion proof submitted for mentor review!');
      await loadAll();
    } catch (err) {
      setProofError(getErrorMessage(err, 'Unable to submit completion proof.'));
    } finally {
      setSubmittingProof(false);
    }
  };

  if (loading) {
    return (
      <div className="flex min-h-[320px] items-center justify-center">
        <Spinner size="lg" />
      </div>
    );
  }

  if (error || !enrollment) {
    return (
      <div className="space-y-4">
        <Link to="/student/certifications" className="text-sm font-medium text-indigo-600 hover:underline">
          ← Back to My Certifications
        </Link>
        <Alert variant="error">{error || 'Enrollment not found.'}</Alert>
      </div>
    );
  }

  const statusBadge = getEnrollmentStatusBadge(enrollment.status);
  const completionBadge = getEnrollmentStatusBadge(enrollment.completion_status);
  const canUpdateProgress =
    enrollment.active &&
    !['verified', 'submitted'].includes(enrollment.status);
  const canSubmitProof =
    enrollment.active &&
    enrollment.progress_percent === 100 &&
    (enrollment.status === 'in_progress' || enrollment.status === 'rejected');
  const latestRejected = verifications.find((v) => v.status === 'rejected');

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
        <div>
          <Link
            to="/student/certifications"
            className="text-xs font-semibold text-indigo-600 hover:underline"
          >
            ← Back to My Certifications
          </Link>
          <h1 className="mt-1 text-2xl font-bold tracking-tight text-slate-900">
            {enrollment.certification?.title}
          </h1>
          <p className="mt-1 text-sm text-slate-500">
            {enrollment.certification?.provider} • {enrollment.certification?.category} •{' '}
            {enrollment.certification?.duration} hrs • Enrolled {formatDate(enrollment.enrollment_date)}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant={statusBadge.variant}>{statusBadge.label}</Badge>
          <Badge variant={completionBadge.variant}>{completionBadge.label}</Badge>
        </div>
      </div>

      <Card>
        <ProgressBar
          value={enrollment.progress_percent}
          label={`Overall Progress${enrollment.current_module ? ` — Current: ${enrollment.current_module}` : ''}`}
        />
        {enrollment.status === 'rejected' && latestRejected?.rejection_reason && (
          <Alert variant="error" className="mt-4" title="Verification Rejected — Action Required">
            {latestRejected.rejection_reason}
          </Alert>
        )}
        {(enrollment.completed_modules || []).length > 0 && (
          <div className="mt-4">
            <p className="text-xs font-semibold uppercase tracking-wide text-slate-500">
              Completed Modules
            </p>
            <div className="mt-2 flex flex-wrap gap-2">
              {enrollment.completed_modules.map((mod) => (
                <Badge key={mod} variant="success">
                  ✓ {mod}
                </Badge>
              ))}
            </div>
          </div>
        )}
      </Card>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <h2 className="text-base font-semibold text-slate-900">Update Learning Progress</h2>
          <p className="mt-1 text-xs text-slate-500">
            Progress cannot decrease. Reaching 100% unlocks completion proof submission.
          </p>

          {!canUpdateProgress ? (
            <Alert variant="info" className="mt-4">
              {enrollment.status === 'submitted'
                ? 'Your completion proof is currently awaiting mentor review.'
                : enrollment.status === 'verified'
                  ? 'Congratulations! This certification is verified and completed.'
                  : 'Progress cannot be modified in the current enrollment state.'}
            </Alert>
          ) : (
            <form onSubmit={handleProgressSubmit} className="mt-4 space-y-4">
              {progressError && <Alert variant="error">{progressError}</Alert>}

              <div>
                <div className="mb-1.5 flex items-center justify-between text-xs font-semibold text-slate-700">
                  <label htmlFor="progress-range">Completion percentage</label>
                  <span className="text-indigo-600">{progressPercent}%</span>
                </div>
                <div className="flex items-center gap-3">
                  <input
                    id="progress-range"
                    type="range"
                    min={enrollment.progress_percent}
                    max={100}
                    value={progressPercent}
                    onChange={(e) => setProgressPercent(Number(e.target.value))}
                    className="w-full accent-indigo-600"
                  />
                  <input
                    type="number"
                    aria-label="Completion percentage number"
                    min={enrollment.progress_percent}
                    max={100}
                    value={progressPercent}
                    onChange={(e) => setProgressPercent(Number(e.target.value))}
                    className="w-20 rounded-lg border border-slate-300 px-2.5 py-1.5 text-sm"
                  />
                </div>
              </div>

              <InputField
                id="current-module"
                label="Current module"
                type="text"
                placeholder="e.g. Module 4: Capstone Project"
                value={currentModule}
                onChange={(e) => setCurrentModule(e.target.value)}
              />

              <div>
                <label
                  htmlFor="add-completed-module"
                  className="mb-1.5 block text-xs font-semibold text-slate-700"
                >
                  Completed modules
                </label>
                <div className="flex gap-2">
                  <input
                    id="add-completed-module"
                    type="text"
                    placeholder="Add a completed module..."
                    value={newModuleInput}
                    onChange={(e) => setNewModuleInput(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') {
                        e.preventDefault();
                        handleAddModule();
                      }
                    }}
                    className="block w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                  />
                  <Button type="button" variant="secondary" onClick={handleAddModule}>
                    Add
                  </Button>
                </div>
                {completedModules.length > 0 && (
                  <div className="mt-2 flex flex-wrap gap-2">
                    {completedModules.map((mod) => (
                      <span
                        key={mod}
                        className="inline-flex items-center gap-1.5 rounded-full bg-slate-100 px-3 py-1 text-xs font-medium text-slate-700"
                      >
                        {mod}
                        <button
                          type="button"
                          onClick={() => handleRemoveModule(mod)}
                          className="text-slate-400 hover:text-rose-600"
                          aria-label={`Remove ${mod}`}
                        >
                          ✕
                        </button>
                      </span>
                    ))}
                  </div>
                )}
              </div>

              <TextareaField
                id="progress-note"
                label="Milestone note (optional)"
                placeholder="Summarize what you completed in this study session..."
                value={note}
                onChange={(e) => setNote(e.target.value)}
              />

              <div className="flex justify-end">
                <Button type="submit" loading={savingProgress}>
                  {savingProgress ? 'Saving...' : 'Save progress update'}
                </Button>
              </div>
            </form>
          )}
        </Card>

        <Card>
          <h2 className="text-base font-semibold text-slate-900">
            Completion Proof & Verification
          </h2>
          <p className="mt-1 text-xs text-slate-500">
            Once your progress reaches 100%, submit your certificate URL or reference ID for mentor approval.
          </p>

          {canSubmitProof ? (
            <form onSubmit={handleProofSubmit} className="mt-4 space-y-4">
              {proofError && <Alert variant="error">{proofError}</Alert>}
              <div>
                <label
                  htmlFor="proof-file"
                  className="mb-1.5 block text-xs font-semibold text-slate-700"
                >
                  Certificate file (PDF, JPG, PNG — max 5 MB)
                </label>
                <input
                  id="proof-file"
                  type="file"
                  accept=".pdf,.jpg,.jpeg,.png,application/pdf,image/jpeg,image/png"
                  onChange={handleProofFileChange}
                  className="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs text-slate-700 file:mr-3 file:rounded-md file:border-0 file:bg-indigo-50 file:px-3 file:py-1.5 file:text-xs file:font-semibold file:text-indigo-700 hover:file:bg-indigo-100"
                />
                {proofFile && (
                  <p className="mt-1 text-xs text-emerald-700">
                    Selected: {proofFile.name} ({Math.max(1, Math.round(proofFile.size / 1024))} KB)
                  </p>
                )}
              </div>
              <InputField
                id="proof-url"
                label="Certificate verification URL (optional if file uploaded)"
                type="url"
                placeholder="https://certificates.example.com/verify/abc123"
                value={proofUrl}
                onChange={(e) => setProofUrl(e.target.value)}
              />
              <InputField
                id="proof-reference"
                label="Certificate reference / credential ID (optional)"
                type="text"
                placeholder="CERT-2026-1234"
                value={proofReference}
                onChange={(e) => setProofReference(e.target.value)}
              />
              <div className="flex justify-end">
                <Button type="submit" loading={submittingProof}>
                  {submittingProof ? 'Submitting...' : 'Submit for verification'}
                </Button>
              </div>
            </form>
          ) : (
            <Alert variant="info" className="mt-4">
              {enrollment.status === 'verified'
                ? 'Your certificate proof has been approved by a reviewer.'
                : enrollment.status === 'submitted'
                  ? 'Proof submitted! Waiting for mentor or admin verification.'
                  : 'Reach 100% progress to unlock completion proof submission.'}
            </Alert>
          )}

          <div className="mt-6 border-t border-slate-100 pt-4">
            <h3 className="text-xs font-semibold uppercase tracking-wide text-slate-500">
              Verification Submissions
            </h3>
            {verifications.length === 0 ? (
              <p className="mt-2 text-xs text-slate-500">No proof submissions yet.</p>
            ) : (
              <ul className="mt-3 space-y-3">
                {verifications.map((ver) => {
                  const vBadge = getEnrollmentStatusBadge(ver.status);
                  const safeLink = safeExternalUrl(ver.proof_url);
                  return (
                    <li
                      key={ver.id}
                      className="rounded-xl border border-slate-200 bg-slate-50/70 p-3 text-xs"
                    >
                      <div className="flex items-center justify-between gap-2">
                        <Badge variant={vBadge.variant}>{vBadge.label}</Badge>
                        <span className="text-slate-500">
                          Submitted {formatDateTime(ver.submitted_at)}
                        </span>
                      </div>
                      {safeLink && (
                        <p className="mt-2 break-all">
                          <span className="font-semibold text-slate-700">Proof URL: </span>
                          <a
                            href={safeLink}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="text-indigo-600 hover:underline"
                          >
                            {safeLink} ↗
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
                      {ver.decided_at && (
                        <p className="mt-1 text-slate-500">
                          Reviewed {formatDateTime(ver.decided_at)}
                          {ver.reviewer_name ? ` by ${ver.reviewer_name}` : ''}
                        </p>
                      )}
                      {ver.status === 'rejected' && ver.rejection_reason && (
                        <Alert variant="error" className="mt-2" title="Mentor rejection reason">
                          {ver.rejection_reason}
                        </Alert>
                      )}
                    </li>
                  );
                })}
              </ul>
            )}
          </div>
        </Card>
      </div>

      <Card>
        <h2 className="text-base font-semibold text-slate-900">Progress History</h2>
        <p className="mt-1 text-xs text-slate-500">
          Chronological audit trail of your recorded milestones.
        </p>
        <div className="mt-4">
          {history.length === 0 ? (
            <EmptyState
              title="No progress milestones logged yet"
              description="Use the progress update form above to record your first study milestone."
            />
          ) : (
            <ol className="relative space-y-4 border-l-2 border-slate-200 pl-5">
              {history.map((entry, idx) => {
                const isLatest = idx === history.length - 1;
                return (
                  <li
                    key={entry.id}
                    className={`relative rounded-xl border p-4 text-sm ${
                      isLatest
                        ? 'border-indigo-300 bg-indigo-50/40 shadow-sm'
                        : 'border-slate-200 bg-white'
                    }`}
                  >
                    <span
                      aria-hidden="true"
                      className={`absolute -left-[27px] top-5 h-3 w-3 rounded-full border-2 border-white ${
                        isLatest ? 'bg-indigo-600 ring-2 ring-indigo-200' : 'bg-slate-400'
                      }`}
                    />
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge variant={entry.progress_percent === 100 ? 'success' : 'info'}>
                          {entry.previous_progress !== undefined && entry.previous_progress !== null
                            ? `${entry.previous_progress}% → ${entry.progress_percent}%`
                            : `${entry.progress_percent}%`}
                        </Badge>
                        <Badge variant={isLatest ? 'indigo' : 'neutral'}>
                          {isLatest ? 'Latest Update' : 'Previous Update'}
                        </Badge>
                        {entry.current_module && (
                          <span className="font-semibold text-slate-900">
                            {entry.current_module}
                          </span>
                        )}
                      </div>
                      <span className="text-xs text-slate-500">
                        {formatDateTime(entry.created_at)}
                      </span>
                    </div>
                    {entry.note && <p className="mt-2 text-slate-600">{entry.note}</p>}
                    {(entry.completed_modules || []).length > 0 && (
                      <div className="mt-2 flex flex-wrap gap-1.5">
                        {entry.completed_modules.map((mod) => (
                          <span
                            key={mod}
                            className="rounded-md bg-slate-100 px-2 py-0.5 text-xs text-slate-700"
                          >
                            {mod}
                          </span>
                        ))}
                      </div>
                    )}
                  </li>
                );
              })}
            </ol>
          )}
        </div>
      </Card>
    </div>
  );
}
