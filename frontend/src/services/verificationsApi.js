import { apiRequest } from './api';

export const verificationsApi = {
  pending() {
    return apiRequest('/verifications/pending');
  },
  history() {
    return apiRequest('/verifications/history');
  },
  getById(id) {
    return apiRequest(`/verifications/${id}`);
  },
  approve(id) {
    return apiRequest(`/verifications/${id}/approve`, {
      method: 'POST',
    });
  },
  reject(id, reason) {
    return apiRequest(`/verifications/${id}/reject`, {
      method: 'POST',
      body: { reason },
    });
  },
};
