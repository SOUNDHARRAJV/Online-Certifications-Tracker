import { useCallback, useEffect, useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { managementApi } from '../../services/managementApi';
import { formatDateTime, getErrorMessage } from '../../utils/formatters';
import { Card } from '../../components/ui/Card';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { Pagination } from '../../components/ui/Pagination';
import { Alert, EmptyState } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import { InputField } from '../../components/ui/FormFields';
import { UsersIcon } from '../../components/ui/Icons';

export function MentorStudentsPage() {
  const [students, setStudents] = useState([]);
  const [pagination, setPagination] = useState(null);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const pageSize = search.trim() ? 100 : 15;

  const loadStudents = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const data = await managementApi.mentorStudents({ page, page_size: pageSize });
      setStudents(data.students || []);
      setPagination(data.pagination || null);
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to load assigned students.'));
    } finally {
      setLoading(false);
    }
  }, [page, pageSize]);

  useEffect(() => {
    loadStudents();
  }, [loadStudents]);

  const filteredStudents = useMemo(() => {
    const query = search.trim().toLowerCase();
    if (!query) return students;
    return students.filter(
      (item) =>
        item.student.name.toLowerCase().includes(query) ||
        item.student.email.toLowerCase().includes(query),
    );
  }, [students, search]);

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">
            Assigned Students
          </h1>
          <p className="mt-1 text-sm text-slate-500">
            Inspect active enrollments, progress milestones, and verification history for your students.
          </p>
        </div>
        <div className="w-full sm:w-72">
          <InputField
            id="mentor-student-search"
            type="search"
            placeholder="Search by student name or email..."
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setPage(1);
            }}
          />
        </div>
      </div>

      {error && (
        <Alert variant="error">
          <div className="flex items-center justify-between gap-4">
            <span>{error}</span>
            <Button size="sm" variant="secondary" onClick={loadStudents}>
              Retry
            </Button>
          </div>
        </Alert>
      )}

      {loading ? (
        <div className="flex min-h-[260px] items-center justify-center">
          <Spinner size="lg" />
        </div>
      ) : filteredStudents.length === 0 ? (
        <EmptyState
          icon={UsersIcon}
          title={search ? 'No matching assigned students' : 'No students assigned yet'}
          description={
            search
              ? 'Try another search query.'
              : 'Administrators can assign students to your mentorship queue.'
          }
        />
      ) : (
        <Card padding="p-0" className="overflow-hidden">
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-left text-sm">
              <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-5 py-3.5">Student</th>
                  <th className="px-5 py-3.5">Active Enrollments</th>
                  <th className="px-5 py-3.5">Last Activity</th>
                  <th className="px-5 py-3.5 text-right">Details</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 bg-white">
                {filteredStudents.map((item) => (
                  <tr key={item.student.id} className="hover:bg-slate-50/70">
                    <td className="px-5 py-4">
                      <p className="font-semibold text-slate-900">{item.student.name}</p>
                      <p className="text-xs text-slate-500">{item.student.email}</p>
                    </td>
                    <td className="px-5 py-4">
                      <Badge variant="info">{item.active_enrollment_count} active</Badge>
                    </td>
                    <td className="px-5 py-4 text-xs text-slate-600">
                      {item.last_activity_at ? formatDateTime(item.last_activity_at) : 'No activity yet'}
                    </td>
                    <td className="px-5 py-4 text-right">
                      <Link
                        to={`/mentor/students/${item.student.id}`}
                        className="inline-flex rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-indigo-700"
                      >
                        View student
                      </Link>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {!search.trim() && (
            <div className="px-5 pb-4">
              <Pagination pagination={pagination} onPageChange={setPage} />
            </div>
          )}
        </Card>
      )}
    </div>
  );
}
