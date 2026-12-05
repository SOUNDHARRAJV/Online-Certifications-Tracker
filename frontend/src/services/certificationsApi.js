import { apiRequest, buildQueryString } from './api';

export const certificationsApi = {
  list(params = {}) {
    return apiRequest(`/certifications${buildQueryString(params)}`);
  },
  getById(id) {
    return apiRequest(`/certifications/${id}`);
  },
  create(payload) {
    return apiRequest('/certifications', {
      method: 'POST',
      body: payload,
    });
  },
  update(id, payload) {
    return apiRequest(`/certifications/${id}`, {
      method: 'PUT',
      body: payload,
    });
  },
  setStatus(id, status) {
    return apiRequest(`/certifications/${id}/status`, {
      method: 'PATCH',
      body: { status },
    });
  },
  deactivate(id) {
    return apiRequest(`/certifications/${id}`, {
      method: 'DELETE',
    });
  },
  assignStudent(certificationId, userId) {
    return apiRequest(`/certs/${certificationId}/enroll`, {
      method: 'POST',
      body: { user_id: Number(userId) },
    });
  },
};
