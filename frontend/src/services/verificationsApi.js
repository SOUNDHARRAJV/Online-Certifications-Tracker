import { apiFetchBlob, apiRequest } from './api';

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
  fetchProofBlob(id, download = false) {
    return apiFetchBlob(`/verifications/${id}/proof${download ? '?download=1' : ''}`);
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
