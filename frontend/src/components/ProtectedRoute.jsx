import { Navigate, Outlet, useLocation } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { getRoleHomePath } from '../utils/formatters';
import { FullPageSpinner } from './ui/Spinner';

export function ProtectedRoute({ allowedRoles }) {
  const { initializing, isAuthenticated, user } = useAuth();
  const location = useLocation();

  if (initializing) {
    return <FullPageSpinner label="Verifying your session..." />;
  }

  if (!isAuthenticated || !user) {
    return <Navigate to="/login" replace state={{ from: location }} />;
  }

  if (Array.isArray(allowedRoles) && allowedRoles.length > 0 && !allowedRoles.includes(user.role)) {
    return <Navigate to={getRoleHomePath(user.role)} replace />;
  }

  return <Outlet />;
}

export function GuestOnlyRoute() {
  const { initializing, isAuthenticated, user } = useAuth();

  if (initializing) {
    return <FullPageSpinner label="Loading workspace..." />;
  }

  if (isAuthenticated && user) {
    return <Navigate to={getRoleHomePath(user.role)} replace />;
  }

  return <Outlet />;
}

export function RoleRedirect() {
  const { initializing, isAuthenticated, user } = useAuth();

  if (initializing) {
    return <FullPageSpinner label="Loading workspace..." />;
  }

  if (!isAuthenticated || !user) {
    return <Navigate to="/login" replace />;
  }

  return <Navigate to={getRoleHomePath(user.role)} replace />;
}
