import { apiRequest, buildQueryString } from './api';

export const managementApi = {
  mentorDashboard() {
    return apiRequest('/mentor/dashboard');
  },
  mentorStudents(params = {}) {
    return apiRequest(`/mentor/students${buildQueryString(params)}`);
  },
  mentorStudent(id) {
    return apiRequest(`/mentor/students/${id}`);
  },
  adminDashboard() {
    return apiRequest('/admin/dashboard');
  },
  listUsers(params = {}) {
    return apiRequest(`/admin/users${buildQueryString(params)}`);
  },
  getUser(id) {
    return apiRequest(`/admin/users/${id}`);
  },
  setUserStatus(id, status) {
    return apiRequest(`/admin/users/${id}/status`, {
      method: 'PATCH',
      body: { status },
    });
  },
  setUserRole(id, role) {
    return apiRequest(`/admin/users/${id}/role`, {
      method: 'PATCH',
      body: { role },
    });
  },
  listAssignments(params = {}) {
    return apiRequest(`/admin/mentor-assignments${buildQueryString(params)}`);
  },
  createAssignment(mentorId, studentId) {
    return apiRequest('/admin/mentor-assignments', {
      method: 'POST',
      body: {
        mentor_id: Number(mentorId),
        student_id: Number(studentId),
      },
    });
  },
  endAssignment(id) {
    return apiRequest(`/admin/mentor-assignments/${id}`, {
      method: 'DELETE',
    });
  },
};
