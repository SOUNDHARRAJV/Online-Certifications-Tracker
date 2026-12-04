import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError, apiRequest, configureApiAuth } from '../services/api';

describe('centralized API client', () => {
  afterEach(() => {
    vi.restoreAllMocks();
    configureApiAuth({ getToken: () => null, onUnauthorized: null });
  });

  it('attaches Bearer token and parses JSON responses', async () => {
    configureApiAuth({ getToken: () => 'jwt-token-123' });
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({ ok: true }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );

    const data = await apiRequest('/auth/me');
    expect(data).toEqual({ ok: true });
    expect(fetchSpy).toHaveBeenCalledWith(
      expect.stringContaining('/auth/me'),
      expect.objectContaining({
        headers: expect.objectContaining({
          Authorization: 'Bearer jwt-token-123',
        }),
      }),
    );
  });

  it('invokes unauthorized handler on 401 and throws ApiError', async () => {
    const onUnauthorized = vi.fn();
    configureApiAuth({ getToken: () => 'expired', onUnauthorized });
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({ message: 'Invalid or expired token' }), {
        status: 401,
        headers: { 'Content-Type': 'application/json' },
      }),
    );

    await expect(apiRequest('/enrollments/me')).rejects.toBeInstanceOf(ApiError);
    expect(onUnauthorized).toHaveBeenCalledTimes(1);
  });

  it('handles 204 No Content cleanly', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(null, { status: 204 }));
    const res = await apiRequest('/admin/users/5/status', { method: 'PATCH', body: { status: 0 } });
    expect(res).toBeNull();
  });
});
