const DEFAULT_API_BASE_URL = 'http://localhost:8080/api';
const DEFAULT_TIMEOUT_MS = 15000;

export const API_BASE_URL = (
  import.meta.env.VITE_API_BASE_URL || DEFAULT_API_BASE_URL
).replace(/\/+$/, '');

export class ApiError extends Error {
  constructor(message, status = 0, data = null) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.data = data;
  }
}

let tokenGetter = () => null;
let unauthorizedHandler = null;

export function configureApiAuth({ getToken, onUnauthorized }) {
  tokenGetter = getToken || (() => null);
  unauthorizedHandler = onUnauthorized || null;
}

export function buildQueryString(params = {}) {
  const searchParams = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null && String(value).trim() !== '') {
      searchParams.set(key, String(value).trim());
    }
  });
  const query = searchParams.toString();
  return query ? `?${query}` : '';
}

export async function apiRequest(path, options = {}) {
  const {
    method = 'GET',
    body,
    headers = {},
    timeoutMs = DEFAULT_TIMEOUT_MS,
    skipAuth = false,
    skipUnauthorizedHandler = false,
  } = options;

  const controller = new AbortController();
  const timeoutId = window.setTimeout(() => controller.abort(), timeoutMs);

  const isFormData = typeof FormData !== 'undefined' && body instanceof FormData;

  const requestHeaders = {
    Accept: 'application/json',
    ...headers,
  };

  if (body !== undefined && !isFormData) {
    requestHeaders['Content-Type'] = 'application/json';
  }

  if (!skipAuth) {
    const token = tokenGetter();
    if (token) {
      requestHeaders.Authorization = `Bearer ${token}`;
    }
  }

  const normalizedPath = path.startsWith('/') ? path : `/${path}`;

  try {
    const response = await fetch(`${API_BASE_URL}${normalizedPath}`, {
      method,
      headers: requestHeaders,
      body: body !== undefined ? (isFormData ? body : JSON.stringify(body)) : undefined,
      signal: controller.signal,
    });

    if (response.status === 204) {
      return null;
    }

    const contentType = response.headers.get('content-type') || '';
    const isJson = contentType.includes('application/json');
    const payload = isJson ? await response.json().catch(() => null) : await response.text().catch(() => '');

    if (!response.ok) {
      const serverMessage =
        (payload && typeof payload === 'object' && payload.message) ||
        (typeof payload === 'string' && payload.trim()) ||
        defaultStatusMessage(response.status);

      if (response.status === 401 && !skipUnauthorizedHandler && unauthorizedHandler) {
        unauthorizedHandler(serverMessage);
      }

      throw new ApiError(serverMessage, response.status, payload);
    }

    return payload;
  } catch (error) {
    if (error instanceof ApiError) {
      throw error;
    }
    if (error && error.name === 'AbortError') {
      throw new ApiError('Request timed out. Please try again.', 408);
    }
    throw new ApiError(
      'Unable to reach the server. Check your connection and try again.',
      0,
    );
  } finally {
    window.clearTimeout(timeoutId);
  }
}

export async function apiFetchBlob(path, options = {}) {
  const { timeoutMs = DEFAULT_TIMEOUT_MS } = options;
  const controller = new AbortController();
  const timeoutId = window.setTimeout(() => controller.abort(), timeoutMs);
  const requestHeaders = {};
  const token = tokenGetter();
  if (token) {
    requestHeaders.Authorization = `Bearer ${token}`;
  }
  const normalizedPath = path.startsWith('/') ? path : `/${path}`;

  try {
    const response = await fetch(`${API_BASE_URL}${normalizedPath}`, {
      method: 'GET',
      headers: requestHeaders,
      signal: controller.signal,
    });
    if (!response.ok) {
      const payload = await response.json().catch(() => null);
      const serverMessage =
        (payload && typeof payload === 'object' && payload.message) ||
        defaultStatusMessage(response.status);
      if (response.status === 401 && unauthorizedHandler) {
        unauthorizedHandler(serverMessage);
      }
      throw new ApiError(serverMessage, response.status, payload);
    }
    const blob = await response.blob();
    const contentType = response.headers.get('content-type') || blob.type || 'application/octet-stream';
    const disposition = response.headers.get('content-disposition') || '';
    const match = disposition.match(/filename="?([^";]+)"?/i);
    return {
      blob,
      contentType,
      filename: match ? match[1] : 'certificate-proof',
    };
  } catch (error) {
    if (error instanceof ApiError) {
      throw error;
    }
    if (error && error.name === 'AbortError') {
      throw new ApiError('Request timed out. Please try again.', 408);
    }
    throw new ApiError(
      'Unable to reach the server. Check your connection and try again.',
      0,
    );
  } finally {
    window.clearTimeout(timeoutId);
  }
}

function defaultStatusMessage(status) {
  switch (status) {
    case 400:
      return 'Invalid request. Please check your input.';
    case 401:
      return 'Your session is invalid or has expired.';
    case 403:
      return 'You do not have permission to perform this action.';
    case 404:
      return 'The requested resource was not found.';
    case 409:
      return 'This action conflicts with the current state.';
    case 422:
      return 'Unable to process the submitted data.';
    case 429:
      return 'Too many requests. Please wait a moment and try again.';
    default:
      return status >= 500
        ? 'A server error occurred. Please try again later.'
        : 'Request failed.';
  }
}
