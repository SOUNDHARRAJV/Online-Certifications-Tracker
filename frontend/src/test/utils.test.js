import { describe, expect, it } from 'vitest';
import {
  clearStoredToken,
  decodeJwtPayload,
  getStoredToken,
  isTokenExpired,
  setStoredToken,
} from '../utils/authStorage';
import {
  getEnrollmentStatusBadge,
  getRoleHomePath,
  safeExternalUrl,
} from '../utils/formatters';

function fakeJwt(payload) {
  const header = btoa(JSON.stringify({ alg: 'HS256', typ: 'JWT' }));
  const body = btoa(JSON.stringify(payload));
  return `${header}.${body}.signature`;
}

describe('authStorage', () => {
  it('persists and clears JWT tokens without passwords', () => {
    clearStoredToken();
    expect(getStoredToken()).toBeNull();
    setStoredToken('abc.def.ghi');
    expect(getStoredToken()).toBe('abc.def.ghi');
    clearStoredToken();
    expect(getStoredToken()).toBeNull();
  });

  it('detects expired vs valid JWT tokens', () => {
    const expired = fakeJwt({ sub: '1', exp: Math.floor(Date.now() / 1000) - 60 });
    const valid = fakeJwt({ sub: '1', exp: Math.floor(Date.now() / 1000) + 3600 });
    expect(isTokenExpired(expired)).toBe(true);
    expect(isTokenExpired(valid)).toBe(false);
    expect(decodeJwtPayload(valid).sub).toBe('1');
    expect(isTokenExpired('malformed')).toBe(true);
  });
});

describe('formatters and URL sanitization', () => {
  it('blocks javascript and data URLs while allowing https/http', () => {
    expect(safeExternalUrl('https://example.com/cert')).toBe('https://example.com/cert');
    expect(safeExternalUrl('http://localhost:8080/proof')).toBe('http://localhost:8080/proof');
    expect(safeExternalUrl('javascript:alert(1)')).toBeNull();
    expect(safeExternalUrl('data:text/html,<script>alert(1)</script>')).toBeNull();
    expect(safeExternalUrl('')).toBeNull();
  });

  it('resolves role home paths and status badges', () => {
    expect(getRoleHomePath('student')).toBe('/student');
    expect(getRoleHomePath('mentor')).toBe('/mentor');
    expect(getRoleHomePath('admin')).toBe('/admin');
    expect(getEnrollmentStatusBadge('verified').variant).toBe('success');
    expect(getEnrollmentStatusBadge('rejected').variant).toBe('danger');
  });
});
