import { useCallback, useEffect, useMemo, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { certificationsApi } from '../../services/certificationsApi';
import { enrollmentsApi } from '../../services/enrollmentsApi';
import { useToast } from '../../context/ToastContext';
import {
  getDifficultyBadge,
  getErrorMessage,
  safeExternalUrl,
} from '../../utils/formatters';
import { Card } from '../../components/ui/Card';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { Modal } from '../../components/ui/Modal';
import { Pagination } from '../../components/ui/Pagination';
import { Alert, EmptyState } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import { InputField, SelectField } from '../../components/ui/FormFields';
import { AwardIcon } from '../../components/ui/Icons';

export function StudentCataloguePage() {
  const toast = useToast();
  const navigate = useNavigate();

  const [certifications, setCertifications] = useState([]);
  const [pagination, setPagination] = useState(null);
  const [enrolledCertIds, setEnrolledCertIds] = useState(new Set());
  const [allFacets, setAllFacets] = useState({ categories: [], providers: [] });

  const [searchInput, setSearchInput] = useState('');
  const [filters, setFilters] = useState({
    search: '',
    category: '',
    provider: '',
    difficulty: '',
    sort: 'created_at',
    order: 'desc',
    page: 1,
    page_size: 9,
  });

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [selectedCert, setSelectedCert] = useState(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [enrollingId, setEnrollingId] = useState(null);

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

  useEffect(() => {
    let active = true;
    Promise.all([
      certificationsApi.list({ page: 1, page_size: 100 }),
      enrollmentsApi.listMine({ page: 1, page_size: 100 }),
    ])
      .then(([catRes, enrRes]) => {
        if (!active) return;
        const items = catRes.certifications || [];
        const categories = Array.from(new Set(items.map((c) => c.category).filter(Boolean))).sort();
        const providers = Array.from(new Set(items.map((c) => c.provider).filter(Boolean))).sort();
        setAllFacets({ categories, providers });
        setEnrolledCertIds(
          new Set((enrRes.enrollments || []).map((e) => e.certification?.id).filter(Boolean)),
        );
      })
      .catch(() => {
        // Non-fatal; main list call surfaces errors if API is unreachable.
      });
    return () => {
      active = false;
    };
  }, []);

  const loadCertifications = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const data = await certificationsApi.list(filters);
      setCertifications(data.certifications || []);
      setPagination(data.pagination || null);
    } catch (err) {
      setError(getErrorMessage(err, 'Failed to load certifications catalogue.'));
    } finally {
      setLoading(false);
    }
  }, [filters]);

  useEffect(() => {
    loadCertifications();
  }, [loadCertifications]);

  const openDetails = async (cert) => {
    setSelectedCert(cert);
    setDetailLoading(true);
    try {
      const data = await certificationsApi.getById(cert.id);
      if (data.certification) {
        setSelectedCert(data.certification);
      }
    } catch (err) {
      toast.error(getErrorMessage(err, 'Could not refresh certification details.'));
    } finally {
      setDetailLoading(false);
    }
  };

  const handleEnroll = async (cert) => {
    if (enrollingId) return;
    setEnrollingId(cert.id);
    try {
      const res = await enrollmentsApi.enroll(cert.id);
      setEnrolledCertIds((prev) => new Set([...prev, cert.id]));
      setSelectedCert(null);
      toast.success(`Enrolled in "${cert.title}"!`);
      if (res?.enrollment?.id) {
        navigate(`/student/certifications/${res.enrollment.id}`);
      }
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to enroll in this certification.'));
    } finally {
      setEnrollingId(null);
    }
  };

  const resetFilters = () => {
    setSearchInput('');
    setFilters({
      search: '',
      category: '',
      provider: '',
      difficulty: '',
      sort: 'created_at',
      order: 'desc',
      page: 1,
      page_size: 9,
    });
  };

  const hasActiveFilters = useMemo(
    () => Boolean(filters.search || filters.category || filters.provider || filters.difficulty),
    [filters],
  );

  const selectedExternalUrl = safeExternalUrl(selectedCert?.url);

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">
          Certification Catalogue
        </h1>
        <p className="mt-1 text-sm text-slate-500">
          Discover approved online certifications and enroll to track your learning journey.
        </p>
      </div>

      <Card>
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
          <InputField
            id="catalogue-search"
            label="Search"
            type="search"
            placeholder="Search by title..."
            value={searchInput}
            onChange={(e) => setSearchInput(e.target.value)}
            className="lg:col-span-2"
          />
          <SelectField
            id="catalogue-category"
            label="Category"
            value={filters.category}
            onChange={(e) => setFilters((p) => ({ ...p, category: e.target.value, page: 1 }))}
          >
            <option value="">All categories</option>
            {allFacets.categories.map((cat) => (
              <option key={cat} value={cat}>
                {cat}
              </option>
            ))}
          </SelectField>
          <SelectField
            id="catalogue-provider"
            label="Provider"
            value={filters.provider}
            onChange={(e) => setFilters((p) => ({ ...p, provider: e.target.value, page: 1 }))}
          >
            <option value="">All providers</option>
            {allFacets.providers.map((prov) => (
              <option key={prov} value={prov}>
                {prov}
              </option>
            ))}
          </SelectField>
          <SelectField
            id="catalogue-difficulty"
            label="Difficulty"
            value={filters.difficulty}
            onChange={(e) => setFilters((p) => ({ ...p, difficulty: e.target.value, page: 1 }))}
          >
            <option value="">All levels</option>
            <option value="beginner">Beginner</option>
            <option value="intermediate">Intermediate</option>
            <option value="advanced">Advanced</option>
          </SelectField>
        </div>

        <div className="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 pt-4">
          <div className="flex items-center gap-2 text-xs text-slate-500">
            <span>Sort by:</span>
            <select
              aria-label="Sort certifications"
              value={`${filters.sort}:${filters.order}`}
              onChange={(e) => {
                const [sort, order] = e.target.value.split(':');
                setFilters((p) => ({ ...p, sort, order, page: 1 }));
              }}
              className="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700"
            >
              <option value="created_at:desc">Newest first</option>
              <option value="name:asc">Title (A–Z)</option>
              <option value="name:desc">Title (Z–A)</option>
            </select>
          </div>
          {hasActiveFilters && (
            <Button variant="ghost" size="sm" onClick={resetFilters}>
              Clear filters
            </Button>
          )}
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
          title="No certifications match your filters"
          description="Try broadening your search keywords or clearing active filters."
          action={
            hasActiveFilters ? (
              <Button variant="secondary" onClick={resetFilters}>
                Reset filters
              </Button>
            ) : null
          }
        />
      ) : (
        <>
          <div className="grid gap-5 md:grid-cols-2 xl:grid-cols-3">
            {certifications.map((cert) => {
              const difficulty = getDifficultyBadge(cert.difficulty);
              const isEnrolled = enrolledCertIds.has(cert.id);
              const isOpen = cert.enrollment_open === 1;
              return (
                <Card key={cert.id} className="flex flex-col justify-between">
                  <div>
                    <div className="flex items-start justify-between gap-2">
                      <span className="text-xs font-semibold uppercase tracking-wide text-indigo-600">
                        {cert.provider}
                      </span>
                      <Badge variant={difficulty.variant}>{difficulty.label}</Badge>
                    </div>
                    <h2 className="mt-2 line-clamp-2 text-base font-semibold text-slate-900">
                      {cert.title}
                    </h2>
                    <p className="mt-2 line-clamp-3 text-sm text-slate-600">
                      {cert.description}
                    </p>

                    <div className="mt-4 flex flex-wrap gap-1.5">
                      {(cert.skills || []).slice(0, 4).map((skill) => (
                        <span
                          key={skill}
                          className="rounded-md bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-700"
                        >
                          {skill}
                        </span>
                      ))}
                      {(cert.skills || []).length > 4 && (
                        <span className="text-xs text-slate-400">
                          +{cert.skills.length - 4} more
                        </span>
                      )}
                    </div>
                  </div>

                  <div className="mt-5 border-t border-slate-100 pt-4">
                    <div className="flex items-center justify-between text-xs text-slate-500">
                      <span>{cert.category}</span>
                      <span>{cert.duration} hrs</span>
                    </div>
                    <div className="mt-3 flex items-center gap-2">
                      <Button
                        variant="secondary"
                        size="sm"
                        className="flex-1"
                        onClick={() => openDetails(cert)}
                      >
                        Details
                      </Button>
                      {isEnrolled ? (
                        <Badge variant="success" className="px-3 py-1.5">
                          Enrolled
                        </Badge>
                      ) : (
                        <Button
                          size="sm"
                          className="flex-1"
                          disabled={!isOpen}
                          loading={enrollingId === cert.id}
                          onClick={() => handleEnroll(cert)}
                        >
                          {isOpen ? 'Enroll' : 'Closed'}
                        </Button>
                      )}
                    </div>
                  </div>
                </Card>
              );
            })}
          </div>
          <Pagination
            pagination={pagination}
            onPageChange={(page) => setFilters((prev) => ({ ...prev, page }))}
          />
        </>
      )}

      <Modal
        open={Boolean(selectedCert)}
        onClose={() => setSelectedCert(null)}
        title={selectedCert?.title || 'Certification Details'}
        description={
          selectedCert
            ? `${selectedCert.provider} • ${selectedCert.category} • ${selectedCert.duration} hours`
            : ''
        }
        maxWidth="max-w-2xl"
      >
        {selectedCert && (
          <div className="space-y-4">
            {detailLoading && (
              <div className="flex items-center gap-2 text-xs text-slate-500">
                <Spinner size="sm" /> Refreshing details...
              </div>
            )}
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant={getDifficultyBadge(selectedCert.difficulty).variant}>
                {getDifficultyBadge(selectedCert.difficulty).label}
              </Badge>
              <Badge variant={selectedCert.enrollment_open === 1 ? 'success' : 'muted'}>
                {selectedCert.enrollment_open === 1 ? 'Enrollment Open' : 'Enrollment Closed'}
              </Badge>
            </div>

            <div>
              <h3 className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                Description
              </h3>
              <p className="mt-1 whitespace-pre-line text-sm leading-6 text-slate-700">
                {selectedCert.description}
              </p>
            </div>

            <div>
              <h3 className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                Skills Covered
              </h3>
              <div className="mt-2 flex flex-wrap gap-2">
                {(selectedCert.skills || []).map((skill) => (
                  <Badge key={skill} variant="neutral">
                    {skill}
                  </Badge>
                ))}
              </div>
            </div>

            {selectedExternalUrl && (
              <div>
                <h3 className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                  Official Program Page
                </h3>
                <a
                  href={selectedExternalUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="mt-1 inline-block break-all text-sm font-medium text-indigo-600 hover:underline"
                >
                  {selectedExternalUrl} ↗
                </a>
              </div>
            )}

            <div className="flex items-center justify-end gap-3 border-t border-slate-100 pt-4">
              <Button variant="secondary" onClick={() => setSelectedCert(null)}>
                Close
              </Button>
              {enrolledCertIds.has(selectedCert.id) ? (
                <Button onClick={() => navigate('/student/certifications')}>
                  Go to My Certifications
                </Button>
              ) : (
                <Button
                  disabled={selectedCert.enrollment_open !== 1}
                  loading={enrollingId === selectedCert.id}
                  onClick={() => handleEnroll(selectedCert)}
                >
                  {selectedCert.enrollment_open === 1 ? 'Enroll Now' : 'Enrollment Closed'}
                </Button>
              )}
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
