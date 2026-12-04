import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from 'react';
import { configureApiAuth } from '../services/api';
import { authApi } from '../services/authApi';
import {
  clearStoredToken,
  getStoredToken,
  isTokenExpired,
  setStoredToken,
} from '../utils/authStorage';

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [token, setToken] = useState(() => getStoredToken());
  const [user, setUser] = useState(null);
  const [initializing, setInitializing] = useState(true);
  const [sessionNotice, setSessionNotice] = useState('');

  const clearSession = useCallback((notice = '') => {
    clearStoredToken();
    setToken(null);
    setUser(null);
    if (notice) {
      setSessionNotice(notice);
    }
  }, []);

  useEffect(() => {
    configureApiAuth({
      getToken: () => getStoredToken(),
      onUnauthorized: () => {
        clearSession('Your session expired or your account is inactive. Please sign in again.');
      },
    });
  }, [clearSession]);

  const validateSession = useCallback(async () => {
    const activeToken = getStoredToken();
    if (!activeToken) {
      setUser(null);
      setInitializing(false);
      return null;
    }
    if (isTokenExpired(activeToken)) {
      clearSession('Your session expired. Please sign in again.');
      setInitializing(false);
      return null;
    }

    try {
      const response = await authApi.getMe();
      setUser(response.user);
      setToken(activeToken);
      return response.user;
    } catch {
      clearSession();
      return null;
    } finally {
      setInitializing(false);
    }
  }, [clearSession]);

  useEffect(() => {
    validateSession();
  }, [validateSession]);

  const login = useCallback(async (email, password) => {
    setSessionNotice('');
    const response = await authApi.login({ email, password });
    setStoredToken(response.token);
    setToken(response.token);
    setUser(response.user);
    return response.user;
  }, []);

  const register = useCallback(async (name, email, password) => {
    setSessionNotice('');
    return authApi.register({ name, email, password });
  }, []);

  const logout = useCallback(() => {
    clearSession('');
  }, [clearSession]);

  const refreshUser = useCallback(async () => {
    const response = await authApi.getMe();
    setUser(response.user);
    return response.user;
  }, []);

  const updateProfileName = useCallback(async (name) => {
    const response = await authApi.updateMe({ name });
    setUser(response.user);
    return response.user;
  }, []);

  const value = useMemo(
    () => ({
      user,
      token,
      initializing,
      isAuthenticated: Boolean(user && token),
      sessionNotice,
      clearSessionNotice: () => setSessionNotice(''),
      login,
      register,
      logout,
      refreshUser,
      updateProfileName,
    }),
    [
      user,
      token,
      initializing,
      sessionNotice,
      login,
      register,
      logout,
      refreshUser,
      updateProfileName,
    ],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error('useAuth must be used inside AuthProvider');
  }
  return ctx;
}
