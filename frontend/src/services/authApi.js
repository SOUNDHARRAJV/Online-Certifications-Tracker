import { apiRequest } from './api';

export const authApi = {
  register(payload) {
    return apiRequest('/auth/register', {
      method: 'POST',
      body: payload,
      skipAuth: true,
      skipUnauthorizedHandler: true,
    });
  },
  login(payload) {
    return apiRequest('/auth/login', {
      method: 'POST',
      body: payload,
      skipAuth: true,
      skipUnauthorizedHandler: true,
    });
  },
  getMe() {
    return apiRequest('/auth/me');
  },
  updateMe(payload) {
    return apiRequest('/auth/me', {
      method: 'PATCH',
      body: payload,
    });
  },
  changePassword(payload) {
    return apiRequest('/auth/change-password', {
      method: 'POST',
      body: payload,
      skipUnauthorizedHandler: true,
    });
  },
};
