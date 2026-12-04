import { useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { getErrorMessage, getRoleHomePath } from '../utils/formatters';
import { AwardIcon } from '../components/ui/Icons';
import { Alert } from '../components/ui/Feedback';
import { Button } from '../components/ui/Button';
import { InputField } from '../components/ui/FormFields';

export function LoginPage() {
  const { login, sessionNotice, clearSessionNotice } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const registeredEmail = location.state?.registeredEmail || '';
  const registeredMessage = location.state?.registeredMessage || '';

  const [email, setEmail] = useState(registeredEmail);
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (event) => {
    event.preventDefault();
    if (submitting) {
      return;
    }
    setError('');
    clearSessionNotice();

    const trimmedEmail = email.trim();
    if (!trimmedEmail || !trimmedEmail.includes('@')) {
      setError('Please enter a valid email address.');
      return;
    }
    if (password.length < 8) {
      setError('Password must be at least 8 characters.');
      return;
    }

    setSubmitting(true);
    try {
      const user = await login(trimmedEmail, password);
      const from = location.state?.from?.pathname;
      const target = from && from.startsWith(`/${user.role}`) ? from : getRoleHomePath(user.role);
      navigate(target, { replace: true });
    } catch (err) {
      setError(getErrorMessage(err, 'Unable to sign in.'));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="flex min-h-screen flex-col justify-center bg-slate-50 px-4 py-12 sm:px-6 lg:px-8">
      <div className="mx-auto w-full max-w-md">
        <div className="flex items-center justify-center gap-3">
          <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-indigo-600 text-white shadow-sm">
            <AwardIcon className="h-6 w-6" />
          </div>
          <div>
            <h1 className="text-xl font-bold tracking-tight text-slate-900">
              Online Certifications Tracker
            </h1>
            <p className="text-xs text-slate-500">Sign in to your learning workspace</p>
          </div>
        </div>

        <div className="mt-8 rounded-2xl border border-slate-200 bg-white p-6 shadow-sm sm:p-8">
          <h2 className="text-lg font-semibold text-slate-900">Welcome back</h2>
          <p className="mt-1 text-sm text-slate-500">
            Enter your credentials to access your dashboard.
          </p>

          <div className="mt-4 space-y-3">
            {registeredMessage && <Alert variant="success">{registeredMessage}</Alert>}
            {sessionNotice && (
              <Alert variant="warning" onClose={clearSessionNotice}>
                {sessionNotice}
              </Alert>
            )}
            {error && <Alert variant="error">{error}</Alert>}
          </div>

          <form onSubmit={handleSubmit} className="mt-6 space-y-4" noValidate>
            <InputField
              id="login-email"
              label="Email address"
              type="email"
              autoComplete="email"
              placeholder="student@example.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />

            <InputField
              id="login-password"
              label="Password"
              type="password"
              autoComplete="current-password"
              placeholder="••••••••"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
            />

            <Button type="submit" loading={submitting} className="w-full" size="lg">
              {submitting ? 'Signing in...' : 'Sign in'}
            </Button>
          </form>

          <p className="mt-6 text-center text-sm text-slate-600">
            New student?{' '}
            <Link to="/register" className="font-semibold text-indigo-600 hover:text-indigo-500">
              Create an account
            </Link>
          </p>
        </div>
      </div>
    </div>
  );
}
