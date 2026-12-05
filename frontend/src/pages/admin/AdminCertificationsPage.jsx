import { useCallback, useEffect, useState } from 'react';
import { certificationsApi } from '../../services/certificationsApi';
import { managementApi } from '../../services/managementApi';
import { useToast } from '../../context/ToastContext';
import {
  formatDate,
  getDifficultyBadge,
  getErrorMessage,
  safeExternalUrl,
} from '../../utils/formatters';
import { Card } from '../../components/ui/Card';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { ConfirmDialog, Modal } from '../../components/ui/Modal';
import { Pagination } from '../../components/ui/Pagination';
import { Alert, EmptyState } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import { InputField, SelectField, TextareaField } from '../../components/ui/FormFields';
import { AwardIcon } from '../../components/ui/Icons';

const EMPTY_FORM = {
  title: '',
  description: '',
  provider: '',
  category: '',
  difficulty: 'beginner',
  duration: '10',
  skillsText: '',
  url: '',
  image_url: '',
  enrollment_open: '1',
  status: '1',
};

export function AdminCertificationsPage() {
  const toast = useToast();

  const [certifications, setCertifications] = useState([]);
  const [pagination, setPagination] = useState(null);
  const [searchInput, setSearchInput] = useState('');
  const [filters, setFilters] = useState({
    search: '',
    difficulty: '',
    status: 'all',
    page: 1,
    page_size: 12,
  });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Modal state
  const [viewTarget, setViewTarget] = useState(null);
  const [formModalOpen, setFormModalOpen] = useState(false);
  const [editingCert, setEditingCert] = useState(null);
  const [form, setForm] = useState(EMPTY_FORM);
  const [formError, setFormError] = useState('');
  const [saving, setSaving] = useState(false);
  const [statusTarget, setStatusTarget] = useState(null);
  const [toggling, setToggling] = useState(false);
  const [assignTarget, setAssignTarget] = useState(null);
  const [students, setStudents] = useState([]);
  const [studentsLoading, setStudentsLoading] = useState(false);
  const [assignStudentId, setAssignStudentId] = useState('');
  const [assignError, setAssignError] = useState('');
  const [assigning, setAssigning] = useState(false);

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

  const loadCertifications = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const data = await certificationsApi.list(filters);
      setCertifications(data.certifications || []);
      setPagination(data.pagination || null);
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to load certifications.'));
    } finally {
      setLoading(false);
    }
  }, [filters]);

  useEffect(() => {
    loadCertifications();
  }, [loadCertifications]);

  const openCreateModal = () => {
    setEditingCert(null);
    setForm(EMPTY_FORM);
    setFormError('');
    setFormModalOpen(true);
  };

  const openEditModal = (cert) => {
    setEditingCert(cert);
    setForm({
      title: cert.title || '',
      description: cert.description || '',
      provider: cert.provider || '',
      category: cert.category || '',
      difficulty: cert.difficulty || 'beginner',
      duration: String(cert.duration ?? ''),
      skillsText: (cert.skills || []).join(', '),
      url: cert.url || '',
      image_url: cert.image_url || '',
      enrollment_open: String(cert.enrollment_open ?? 1),
      status: String(cert.status ?? 1),
    });
    setFormError('');
    setFormModalOpen(true);
  };

  const handleFormSubmit = async (event) => {
    event.preventDefault();
    if (saving) return;
    setFormError('');

    const title = form.title.trim();
    const description = form.description.trim();
    const provider = form.provider.trim();
    const category = form.category.trim();
    const duration = Number(form.duration);
    const skills = form.skillsText
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean);
    const url = form.url.trim();
    const imageUrl = form.image_url.trim();

    if (!title || !description || !provider || !category) {
      setFormError('Title, description, provider, and category are required.');
      return;
    }
    if (!Number.isFinite(duration) || duration <= 0 || duration > 99999.99) {
      setFormError('Duration must be a positive number of hours.');
      return;
    }
    if (skills.length === 0) {
      setFormError('Provide at least one skill (comma-separated).');
      return;
    }
    if (url && !safeExternalUrl(url)) {
      setFormError('Course URL must be a valid http:// or https:// URL.');
      return;
    }
    if (imageUrl && !safeExternalUrl(imageUrl)) {
      setFormError('Image URL must be a valid http:// or https:// URL.');
      return;
    }

    const payload = {
      title,
      description,
      provider,
      category,
      difficulty: form.difficulty,
      duration: Math.round(duration * 100) / 100,
      skills,
      url,
      image_url: imageUrl,
      enrollment_open: Number(form.enrollment_open),
      status: Number(form.status),
    };

    setSaving(true);
    try {
      if (editingCert) {
        await certificationsApi.update(editingCert.id, payload);
        toast.success(`Updated "${title}".`);
      } else {
        await certificationsApi.create(payload);
        toast.success(`Created "${title}".`);
      }
      setFormModalOpen(false);
      await loadCertifications();
    } catch (err) {
      setFormError(getErrorMessage(err, 'Failed to save certification.'));
    } finally {
      setSaving(false);
    }
  };

  const handleToggleStatus = async () => {
    if (!statusTarget || toggling) return;
    const nextStatus = statusTarget.status === 1 ? 0 : 1;
    setToggling(true);
    try {
      if (nextStatus === 0) {
        await certificationsApi.deactivate(statusTarget.id);
        toast.success(`Soft-deleted "${statusTarget.title}".`);
      } else {
        await certificationsApi.setStatus(statusTarget.id, 1);
        toast.success(`Activated "${statusTarget.title}".`);
      }
      setStatusTarget(null);
      await loadCertifications();
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to update certification status.'));
    } finally {
      setToggling(false);
    }
  };

  const handleToggleEnrollmentOpen = async (cert) => {
    const nextOpen = cert.enrollment_open === 1 ? 0 : 1;
    try {
      await certificationsApi.update(cert.id, { enrollment_open: nextOpen });
      toast.success(
        nextOpen === 1
          ? `Opened enrollment for "${cert.title}".`
          : `Closed enrollment for "${cert.title}".`,
      );
      await loadCertifications();
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to update enrollment availability.'));
    }
  };

  const openAssignModal = async (cert) => {
    setAssignTarget(cert);
    setAssignStudentId('');
    setAssignError('');
    if (students.length === 0) {
      setStudentsLoading(true);
      try {
        const res = await managementApi.listUsers({ role: 'student', page: 1, page_size: 100 });
        setStudents((res.users || []).filter((u) => u.status === 1));
      } catch (err) {
        setAssignError(getErrorMessage(err, 'Unable to load active students.'));
      } finally {
        setStudentsLoading(false);
      }
    }
  };

  const handleAssignSubmit = async (event) => {
    event.preventDefault();
    if (!assignTarget || assigning) return;
    setAssignError('');
    if (!assignStudentId) {
      setAssignError('Please select an active student.');
      return;
    }
    setAssigning(true);
    try {
      await certificationsApi.assignStudent(assignTarget.id, assignStudentId);
      const chosen = students.find((s) => String(s.id) === String(assignStudentId));
      toast.success(
        `Assigned "${assignTarget.title}" to ${chosen ? chosen.name : `Student #${assignStudentId}`}.`,
      );
      setAssignTarget(null);
    } catch (err) {
      setAssignError(getErrorMessage(err, 'Unable to assign certification to student.'));
    } finally {
      setAssigning(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">
            Certification Administration
          </h1>
          <p className="mt-1 text-sm text-slate-500">
            Create, edit, activate, and deactivate certifications in the catalogue.
          </p>
        </div>
        <Button onClick={openCreateModal}>+ New Certification</Button>
      </div>

      <Card>
        <div className="grid gap-4 sm:grid-cols-3">
          <InputField
            id="admin-cert-search"
            label="Search title"
            type="search"
            placeholder="Search certifications..."
            value={searchInput}
            onChange={(e) => setSearchInput(e.target.value)}
          />
          <SelectField
            id="admin-cert-difficulty"
            label="Difficulty"
            value={filters.difficulty}
            onChange={(e) => setFilters((p) => ({ ...p, difficulty: e.target.value, page: 1 }))}
          >
            <option value="">All levels</option>
            <option value="beginner">Beginner</option>
            <option value="intermediate">Intermediate</option>
            <option value="advanced">Advanced</option>
          </SelectField>
          <SelectField
            id="admin-cert-status"
            label="Catalogue Status"
            value={filters.status}
            onChange={(e) => setFilters((p) => ({ ...p, status: e.target.value, page: 1 }))}
          >
            <option value="all">All (Active & Inactive)</option>
            <option value="active">Active</option>
            <option value="inactive">Inactive</option>
          </SelectField>
        </div>
      </Card>

      {error && (
        <Alert variant="error">
          <div className="flex items-center justify-between gap-4">
            <span>{error}</span>
            <Button size="sm" variant="secondary" onClick={loadCertifications}>
              Retry
            </Button>
          </div>
        </Alert>
      )}

      {loading ? (
        <div className="flex min-h-[260px] items-center justify-center">
          <Spinner size="lg" />
        </div>
      ) : certifications.length === 0 ? (
        <EmptyState
          icon={AwardIcon}
          title="No certifications found"
          description="Try adjusting your filters or create a new certification."
          action={<Button onClick={openCreateModal}>Create Certification</Button>}
        />
      ) : (
        <Card padding="p-0" className="overflow-hidden">
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-left text-sm">
              <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-5 py-3.5">Certification</th>
                  <th className="px-5 py-3.5">Category & Level</th>
                  <th className="px-5 py-3.5">Duration</th>
                  <th className="px-5 py-3.5">Enrollment</th>
                  <th className="px-5 py-3.5">Status</th>
                  <th className="px-5 py-3.5 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 bg-white">
                {certifications.map((cert) => {
                  const diff = getDifficultyBadge(cert.difficulty);
                  return (
                    <tr key={cert.id} className="hover:bg-slate-50/70">
                      <td className="px-5 py-4">
                        <p className="font-semibold text-slate-900">{cert.title}</p>
                        <p className="text-xs text-slate-500">{cert.provider}</p>
                      </td>
                      <td className="px-5 py-4">
                        <p className="text-xs font-medium text-slate-700">{cert.category}</p>
                        <div className="mt-1">
                          <Badge variant={diff.variant}>{diff.label}</Badge>
                        </div>
                      </td>
                      <td className="whitespace-nowrap px-5 py-4 text-xs text-slate-600">
                        {cert.duration} hrs
                      </td>
                      <td className="whitespace-nowrap px-5 py-4">
                        <Badge variant={cert.enrollment_open === 1 ? 'success' : 'muted'}>
                          {cert.enrollment_open === 1 ? 'Open' : 'Closed'}
                        </Badge>
                      </td>
                      <td className="whitespace-nowrap px-5 py-4">
                        <Badge variant={cert.status === 1 ? 'success' : 'danger'}>
                          {cert.status === 1 ? 'Active' : 'Inactive'}
                        </Badge>
                      </td>
                      <td className="whitespace-nowrap px-5 py-4 text-right">
                        <div className="flex items-center justify-end gap-2">
                          <Button size="sm" variant="ghost" onClick={() => setViewTarget(cert)}>
                            View
                          </Button>
                          <Button size="sm" variant="secondary" onClick={() => openEditModal(cert)}>
                            Edit
                          </Button>
                          <Button
                            size="sm"
                            variant="secondary"
                            onClick={() => handleToggleEnrollmentOpen(cert)}
                          >
                            {cert.enrollment_open === 1 ? 'Close Enroll' : 'Open Enroll'}
                          </Button>
                          {cert.status === 1 && (
                            <Button
                              size="sm"
                              variant="secondary"
                              onClick={() => openAssignModal(cert)}
                            >
                              Assign Student
                            </Button>
                          )}
                          <Button
                            size="sm"
                            variant={cert.status === 1 ? 'danger' : 'success'}
                            onClick={() => setStatusTarget(cert)}
                          >
                            {cert.status === 1 ? 'Delete' : 'Activate'}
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
        open={Boolean(viewTarget)}
        onClose={() => setViewTarget(null)}
        title={viewTarget?.title || 'Certification'}
        description={viewTarget ? `${viewTarget.provider} • ${viewTarget.category}` : ''}
        maxWidth="max-w-2xl"
      >
        {viewTarget && (
          <div className="space-y-4 text-sm">
            <div className="flex flex-wrap gap-2">
              <Badge variant={getDifficultyBadge(viewTarget.difficulty).variant}>
                {getDifficultyBadge(viewTarget.difficulty).label}
              </Badge>
              <Badge variant={viewTarget.status === 1 ? 'success' : 'danger'}>
                {viewTarget.status === 1 ? 'Active' : 'Inactive'}
              </Badge>
              <Badge variant={viewTarget.enrollment_open === 1 ? 'info' : 'muted'}>
                {viewTarget.enrollment_open === 1 ? 'Enrollment Open' : 'Enrollment Closed'}
              </Badge>
            </div>
            <p className="whitespace-pre-line text-slate-700">{viewTarget.description}</p>
            <div>
              <p className="text-xs font-semibold uppercase text-slate-500">Skills</p>
              <div className="mt-1.5 flex flex-wrap gap-1.5">
                {(viewTarget.skills || []).map((skill) => (
                  <Badge key={skill}>{skill}</Badge>
                ))}
              </div>
            </div>
            <div className="grid grid-cols-2 gap-3 rounded-xl bg-slate-50 p-3 text-xs">
              <div>
                <span className="text-slate-500">Duration: </span>
                <span className="font-semibold text-slate-800">{viewTarget.duration} hrs</span>
              </div>
              <div>
                <span className="text-slate-500">Created: </span>
                <span className="font-semibold text-slate-800">{formatDate(viewTarget.created_at)}</span>
              </div>
            </div>
            {safeExternalUrl(viewTarget.url) && (
              <a
                href={safeExternalUrl(viewTarget.url)}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-block break-all text-indigo-600 hover:underline"
              >
                {viewTarget.url} ↗
              </a>
            )}
          </div>
        )}
      </Modal>

      <Modal
        open={formModalOpen}
        onClose={() => setFormModalOpen(false)}
        title={editingCert ? 'Edit Certification' : 'Create Certification'}
        maxWidth="max-w-2xl"
      >
        <form onSubmit={handleFormSubmit} className="space-y-4">
          {formError && <Alert variant="error">{formError}</Alert>}
          <div className="grid gap-4 sm:grid-cols-2">
            <InputField
              id="cert-title"
              label="Title"
              value={form.title}
              onChange={(e) => setForm((p) => ({ ...p, title: e.target.value }))}
              className="sm:col-span-2"
              required
            />
            <InputField
              id="cert-provider"
              label="Provider"
              placeholder="e.g. Google, AWS, Coursera"
              value={form.provider}
              onChange={(e) => setForm((p) => ({ ...p, provider: e.target.value }))}
              required
            />
            <InputField
              id="cert-category"
              label="Category"
              placeholder="e.g. Cloud Computing"
              value={form.category}
              onChange={(e) => setForm((p) => ({ ...p, category: e.target.value }))}
              required
            />
            <SelectField
              id="cert-difficulty"
              label="Difficulty"
              value={form.difficulty}
              onChange={(e) => setForm((p) => ({ ...p, difficulty: e.target.value }))}
            >
              <option value="beginner">Beginner</option>
              <option value="intermediate">Intermediate</option>
              <option value="advanced">Advanced</option>
            </SelectField>
            <InputField
              id="cert-duration"
              label="Duration (hours)"
              type="number"
              step="0.5"
              min="0.5"
              value={form.duration}
              onChange={(e) => setForm((p) => ({ ...p, duration: e.target.value }))}
              required
            />
            <InputField
              id="cert-skills"
              label="Skills (comma-separated)"
              placeholder="Go, SQL, Docker"
              value={form.skillsText}
              onChange={(e) => setForm((p) => ({ ...p, skillsText: e.target.value }))}
              className="sm:col-span-2"
              required
            />
            <TextareaField
              id="cert-description"
              label="Description"
              value={form.description}
              onChange={(e) => setForm((p) => ({ ...p, description: e.target.value }))}
              className="sm:col-span-2"
              required
            />
            <InputField
              id="cert-url"
              label="Course URL (optional)"
              type="url"
              placeholder="https://..."
              value={form.url}
              onChange={(e) => setForm((p) => ({ ...p, url: e.target.value }))}
            />
            <InputField
              id="cert-image-url"
              label="Image URL (optional)"
              type="url"
              placeholder="https://..."
              value={form.image_url}
              onChange={(e) => setForm((p) => ({ ...p, image_url: e.target.value }))}
            />
            <SelectField
              id="cert-enrollment-open"
              label="Enrollment Availability"
              value={form.enrollment_open}
              onChange={(e) => setForm((p) => ({ ...p, enrollment_open: e.target.value }))}
            >
              <option value="1">Open for enrollment</option>
              <option value="0">Closed</option>
            </SelectField>
            <SelectField
              id="cert-status"
              label="Visibility Status"
              value={form.status}
              onChange={(e) => setForm((p) => ({ ...p, status: e.target.value }))}
            >
              <option value="1">Active</option>
              <option value="0">Inactive</option>
            </SelectField>
          </div>
          <div className="flex justify-end gap-2 border-t border-slate-100 pt-4">
            <Button variant="secondary" onClick={() => setFormModalOpen(false)} disabled={saving}>
              Cancel
            </Button>
            <Button type="submit" loading={saving}>
              {saving ? 'Saving...' : editingCert ? 'Save changes' : 'Create certification'}
            </Button>
          </div>
        </form>
      </Modal>

      <Modal
        open={Boolean(assignTarget)}
        onClose={() => setAssignTarget(null)}
        title={`Assign Certification — ${assignTarget?.title || ''}`}
        description="Assign an active certification directly to a student, even if public enrollment is closed."
      >
        <form onSubmit={handleAssignSubmit} className="space-y-4">
          {assignError && <Alert variant="error">{assignError}</Alert>}
          {studentsLoading ? (
            <div className="flex justify-center py-4">
              <Spinner />
            </div>
          ) : (
            <SelectField
              id="assign-cert-student"
              label="Select Active Student"
              value={assignStudentId}
              onChange={(e) => setAssignStudentId(e.target.value)}
              required
            >
              <option value="">Choose a student...</option>
              {students.map((student) => (
                <option key={student.id} value={student.id}>
                  {student.name} ({student.email})
                </option>
              ))}
            </SelectField>
          )}
          <div className="flex justify-end gap-2 border-t border-slate-100 pt-4">
            <Button variant="secondary" onClick={() => setAssignTarget(null)} disabled={assigning}>
              Cancel
            </Button>
            <Button type="submit" loading={assigning} disabled={studentsLoading}>
              {assigning ? 'Assigning...' : 'Assign Certification'}
            </Button>
          </div>
        </form>
      </Modal>

      <ConfirmDialog
        open={Boolean(statusTarget)}
        onClose={() => setStatusTarget(null)}
        onConfirm={handleToggleStatus}
        loading={toggling}
        title={statusTarget?.status === 1 ? 'Soft-delete certification?' : 'Activate certification?'}
        message={
          statusTarget?.status === 1
            ? `Soft-deleting "${statusTarget?.title}" hides it from students and blocks new enrollments while preserving historical records.`
            : `Activating "${statusTarget?.title}" makes it visible in the certification catalogue again.`
        }
        confirmLabel={statusTarget?.status === 1 ? 'Delete' : 'Activate'}
        confirmVariant={statusTarget?.status === 1 ? 'danger' : 'primary'}
      />
    </div>
  );
}
