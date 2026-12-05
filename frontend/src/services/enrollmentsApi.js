import { apiRequest, buildQueryString } from './api';

export const enrollmentsApi = {
  getStudentDashboard() {
    return apiRequest('/student/dashboard');
  },
  enroll(certificationId) {
    return apiRequest('/enrollments', {
      method: 'POST',
      body: { certification_id: Number(certificationId) },
    });
  },
  listMine(params = {}) {
    return apiRequest(`/enrollments/me${buildQueryString(params)}`);
  },
  history(params = {}) {
    return apiRequest(`/enrollments/history${buildQueryString(params)}`);
  },
  getById(id) {
    return apiRequest(`/enrollments/${id}`);
  },
  setStatus(id, status) {
    return apiRequest(`/enrollments/${id}/status`, {
      method: 'PATCH',
      body: { status },
    });
  },
  updateProgress(id, payload) {
    return apiRequest(`/enrollments/${id}/progress`, {
      method: 'POST',
      body: payload,
    });
  },
  progressHistory(id) {
    return apiRequest(`/enrollments/${id}/progress`);
  },
  submitProof(id, payload) {
    return apiRequest(`/enrollments/${id}/proof`, {
      method: 'POST',
      body: payload,
    });
  },
  listVerifications(id) {
    return apiRequest(`/enrollments/${id}/verifications`);
  },
  adminList(params = {}) {
    return apiRequest(`/admin/enrollments${buildQueryString(params)}`);
  },
  adminOverrideProgress(id, payload) {
    return apiRequest(`/admin/enrollments/${id}/progress`, {
      method: 'PUT',
      body: payload,
    });
  },
  verifyEnrollment(id, payload) {
    return apiRequest(`/certs/enrollments/${id}/verify`, {
      method: 'POST',
      body: payload,
    });
  },
};
