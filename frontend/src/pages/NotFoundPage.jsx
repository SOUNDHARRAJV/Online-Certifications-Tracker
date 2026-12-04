import { Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { getRoleHomePath } from '../utils/formatters';

export function NotFoundPage() {
  const { isAuthenticated, user } = useAuth();
  const home = isAuthenticated && user ? getRoleHomePath(user.role) : '/login';

  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-slate-50 px-4 text-center">
      <p className="text-sm font-semibold uppercase tracking-wider text-indigo-600">404</p>
      <h1 className="mt-2 text-2xl font-bold text-slate-900">Page not found</h1>
      <p className="mt-2 max-w-md text-sm text-slate-600">
        The page you requested does not exist or you may have followed an outdated link.
      </p>
      <Link
        to={home}
        className="mt-6 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700"
      >
        Return to workspace
      </Link>
    </div>
  );
}
