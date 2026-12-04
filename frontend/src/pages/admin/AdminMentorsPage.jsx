import { useCallback, useEffect, useMemo, useState } from 'react';
import { managementApi } from '../../services/managementApi';
import { useToast } from '../../context/ToastContext';
import { formatDateTime, getErrorMessage } from '../../utils/formatters';
import { Card } from '../../components/ui/Card';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { ConfirmDialog } from '../../components/ui/Modal';
import { Pagination } from '../../components/ui/Pagination';
import { Alert, EmptyState } from '../../components/ui/Feedback';
import { Spinner } from '../../components/ui/Spinner';
import { SelectField } from '../../components/ui/FormFields';
import { UsersIcon } from '../../components/ui/Icons';

export function AdminMentorsPage() {
  const toast = useToast();

  const [mentors, setMentors] = useState([]);
  const [students, setStudents] = useState([]);
  const [assignments, setAssignments] = useState([]);
  const [pagination, setPagination] = useState(null);
  const [page, setPage] = useState(1);

  const [selectedMentorId, setSelectedMentorId] = useState('');
  const [selectedStudentId, setSelectedStudentId] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [assigning, setAssigning] = useState(false);
  const [endTarget, setEndTarget] = useState(null);
  const [ending, setEnding] = useState(false);

  const loadData = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const [mentorsRes, studentsRes, assignmentsRes] = await Promise.all([
        managementApi.listUsers({ role: 'mentor', page: 1, page_size: 100 }),
        managementApi.listUsers({ role: 'student', page: 1, page_size: 100 }),
        managementApi.listAssignments({ page, page_size: 100 }),
      ]);
      const activeMentors = (mentorsRes.users || []).filter((u) => u.status === 1);
      const activeStudents = (studentsRes.users || []).filter((u) => u.status === 1);
      setMentors(activeMentors);
      setStudents(activeStudents);
      setAssignments(assignmentsRes.assignments || []);
      setPagination(assignmentsRes.pagination || null);
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to load mentor allocations.'));
    } finally {
      setLoading(false);
    }
  }, [page]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const activeByStudent = useMemo(() => {
    const map = new Map();
    assignments.forEach((a) => {
      if (a.active) {
        map.set(a.student.id, a);
      }
    });
    return map;
  }, [assignments]);

  const allocationCounts = useMemo(() => {
    const counts = new Map();
    assignments.forEach((a) => {
      if (a.active) {
        counts.set(a.mentor.id, (counts.get(a.mentor.id) || 0) + 1);
      }
    });
    return counts;
  }, [assignments]);

  const existingStudentAssignment = selectedStudentId
    ? activeByStudent.get(Number(selectedStudentId))
    : null;

  const handleAssign = async (event) => {
    event.preventDefault();
    if (assigning) return;
    if (!selectedMentorId || !selectedStudentId) {
      toast.error('Please select both a mentor and a student.');
      return;
    }

    setAssigning(true);
    try {
      await managementApi.createAssignment(selectedMentorId, selectedStudentId);
      toast.success(
        existingStudentAssignment
          ? 'Student reassigned to new mentor.'
          : 'Mentor assigned successfully.',
      );
      setSelectedStudentId('');
      await loadData();
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to create mentor assignment.'));
    } finally {
      setAssigning(false);
    }
  };

  const handleEndAssignment = async () => {
    if (!endTarget || ending) return;
    setEnding(true);
    try {
      await managementApi.endAssignment(endTarget.id);
      toast.success('Mentor assignment ended.');
      setEndTarget(null);
      await loadData();
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to end mentor assignment.'));
    } finally {
      setEnding(false);
    }
  };

  if (loading) {
    return (
      <div className="flex min-h-[320px] items-center justify-center">
        <Spinner size="lg" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">
          Mentor Administration
        </h1>
        <p className="mt-1 text-sm text-slate-500">
          Assign or reassign mentors to active students while preserving full historical audit logs.
        </p>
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

      <div className="grid gap-6 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <h2 className="text-base font-semibold text-slate-900">
            Assign or Reassign Mentor
          </h2>
          <p className="mt-1 text-xs text-slate-500">
            Each student can have at most one active mentor. Reassigning automatically ends the previous active mapping.
          </p>

          <form onSubmit={handleAssign} className="mt-4 grid gap-4 sm:grid-cols-2">
            <SelectField
              id="assign-mentor"
              label="Active Mentor"
              value={selectedMentorId}
              onChange={(e) => setSelectedMentorId(e.target.value)}
              required
            >
              <option value="">Select a mentor...</option>
              {mentors.map((m) => (
                <option key={m.id} value={m.id}>
                  {m.name} ({allocationCounts.get(m.id) || 0} active)
                </option>
              ))}
            </SelectField>

            <SelectField
              id="assign-student"
              label="Active Student"
              value={selectedStudentId}
              onChange={(e) => setSelectedStudentId(e.target.value)}
              required
            >
              <option value="">Select a student...</option>
              {students.map((s) => {
                const current = activeByStudent.get(s.id);
                return (
                  <option key={s.id} value={s.id}>
                    {s.name}
                    {current ? ` (Assigned: ${current.mentor.name})` : ' (Unassigned)'}
                  </option>
                );
              })}
            </SelectField>

            {existingStudentAssignment && (
              <div className="sm:col-span-2">
                <Alert variant="warning">
                  This student is currently assigned to{' '}
                  <strong>{existingStudentAssignment.mentor.name}</strong>. Submitting will end that assignment and create a new one.
                </Alert>
              </div>
            )}

            <div className="flex justify-end sm:col-span-2">
              <Button type="submit" loading={assigning}>
                {existingStudentAssignment ? 'Reassign mentor' : 'Assign mentor'}
              </Button>
            </div>
          </form>
        </Card>

        <Card>
          <h2 className="text-base font-semibold text-slate-900">Mentor Allocation</h2>
          <p className="mt-1 text-xs text-slate-500">
            Active student count per mentor.
          </p>
          <div className="mt-4">
            {mentors.length === 0 ? (
              <p className="text-sm text-slate-500">No active mentors available.</p>
            ) : (
              <ul className="divide-y divide-slate-100">
                {mentors.map((mentor) => (
                  <li key={mentor.id} className="flex items-center justify-between py-2.5 text-sm">
                    <div className="min-w-0">
                      <p className="truncate font-medium text-slate-900">{mentor.name}</p>
                      <p className="truncate text-xs text-slate-500">{mentor.email}</p>
                    </div>
                    <Badge variant="indigo">
                      {allocationCounts.get(mentor.id) || 0} students
                    </Badge>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </Card>
      </div>

      <Card padding="p-0" className="overflow-hidden">
        <div className="border-b border-slate-200 px-5 py-4">
          <h2 className="text-base font-semibold text-slate-900">Assignment History</h2>
          <p className="mt-0.5 text-xs text-slate-500">
            All active and past mentor-student mappings.
          </p>
        </div>

        {assignments.length === 0 ? (
          <div className="p-6">
            <EmptyState
              icon={UsersIcon}
              title="No mentor assignments yet"
              description="Use the assignment form above to pair a mentor with a student."
            />
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-left text-sm">
              <thead className="bg-slate-50 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-5 py-3.5">Mentor</th>
                  <th className="px-5 py-3.5">Student</th>
                  <th className="px-5 py-3.5">Status</th>
                  <th className="px-5 py-3.5">Assigned</th>
                  <th className="px-5 py-3.5">Ended</th>
                  <th className="px-5 py-3.5 text-right">Action</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100 bg-white">
                {assignments.map((a) => (
                  <tr key={a.id} className="hover:bg-slate-50/70">
                    <td className="px-5 py-4">
                      <p className="font-semibold text-slate-900">{a.mentor.name}</p>
                      <p className="text-xs text-slate-500">{a.mentor.email}</p>
                    </td>
                    <td className="px-5 py-4">
                      <p className="font-semibold text-slate-900">{a.student.name}</p>
                      <p className="text-xs text-slate-500">{a.student.email}</p>
                    </td>
                    <td className="whitespace-nowrap px-5 py-4">
                      <Badge variant={a.active ? 'success' : 'muted'}>
                        {a.active ? 'Active' : 'Ended'}
                      </Badge>
                    </td>
                    <td className="whitespace-nowrap px-5 py-4 text-xs text-slate-600">
                      {formatDateTime(a.created_at)}
                    </td>
                    <td className="whitespace-nowrap px-5 py-4 text-xs text-slate-500">
                      {a.ended_at ? formatDateTime(a.ended_at) : '—'}
                    </td>
                    <td className="whitespace-nowrap px-5 py-4 text-right">
                      {a.active ? (
                        <Button
                          size="sm"
                          variant="danger"
                          onClick={() => setEndTarget(a)}
                        >
                          End assignment
                        </Button>
                      ) : (
                        <span className="text-xs text-slate-400">Archived</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        <div className="px-5 pb-4">
          <Pagination pagination={pagination} onPageChange={setPage} />
        </div>
      </Card>

      <ConfirmDialog
        open={Boolean(endTarget)}
        onClose={() => setEndTarget(null)}
        onConfirm={handleEndAssignment}
        loading={ending}
        title="End mentor assignment?"
        message={`End the active pairing between ${endTarget?.mentor?.name} and ${endTarget?.student?.name}? The assignment record will remain in history.`}
        confirmLabel="End assignment"
        confirmVariant="danger"
      />
    </div>
  );
}
