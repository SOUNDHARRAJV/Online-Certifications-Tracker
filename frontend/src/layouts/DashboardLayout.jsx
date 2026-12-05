import { useState } from 'react';
import { Link, NavLink, Outlet, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import {
  AwardIcon,
  BookOpenIcon,
  HomeIcon,
  MenuIcon,
  SettingsIcon,
  ShieldCheckIcon,
  UsersIcon,
} from '../components/ui/Icons';
import { Badge } from '../components/ui/Badge';

const NAV_BY_ROLE = {
  student: [
    { to: '/student', label: 'Dashboard', icon: HomeIcon, end: true },
    { to: '/student/catalogue', label: 'Catalogue', icon: BookOpenIcon },
    { to: '/student/certifications', label: 'My Certifications', icon: AwardIcon },
    { to: '/student/profile', label: 'Settings', icon: SettingsIcon },
  ],
  mentor: [
    { to: '/mentor', label: 'Dashboard', icon: HomeIcon, end: true },
    { to: '/mentor/students', label: 'Assigned Students', icon: UsersIcon },
    { to: '/mentor/verifications', label: 'Verification Centre', icon: ShieldCheckIcon },
    { to: '/mentor/profile', label: 'Settings', icon: SettingsIcon },
  ],
  admin: [
    { to: '/admin', label: 'Dashboard', icon: HomeIcon, end: true },
    { to: '/admin/certifications', label: 'Certifications', icon: AwardIcon },
    { to: '/admin/enrollments', label: 'Enrollments', icon: ShieldCheckIcon },
    { to: '/admin/users', label: 'Users', icon: UsersIcon },
    { to: '/admin/mentors', label: 'Mentor Assignments', icon: BookOpenIcon },
    { to: '/admin/verifications', label: 'Verifications', icon: ShieldCheckIcon },
    { to: '/admin/profile', label: 'Settings', icon: SettingsIcon },
  ],
};

export function DashboardLayout() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  const navItems = NAV_BY_ROLE[user?.role] || [];

  const handleLogout = () => {
    logout();
    navigate('/login', { replace: true });
  };

  const roleBadgeVariant =
    user?.role === 'admin' ? 'indigo' : user?.role === 'mentor' ? 'info' : 'success';

  const SidebarContent = (
    <div className="flex h-full flex-col justify-between bg-slate-900 px-4 py-6 text-slate-200">
      <div>
        <Link
          to={`/${user?.role || ''}`}
          onClick={() => setMobileMenuOpen(false)}
          className="flex items-center gap-3 px-2"
        >
          <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-indigo-600 text-white shadow-sm">
            <AwardIcon className="h-5 w-5" />
          </div>
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold text-white">CertTracker</p>
            <p className="truncate text-[11px] text-slate-400">Certifications Portal</p>
          </div>
        </Link>

        <nav className="mt-8 space-y-1" aria-label="Main navigation">
          {navItems.map((item) => {
            const Icon = item.icon;
            return (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                onClick={() => setMobileMenuOpen(false)}
                className={({ isActive }) =>
                  `flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition ${
                    isActive
                      ? 'bg-indigo-600 text-white shadow-sm'
                      : 'text-slate-300 hover:bg-slate-800 hover:text-white'
                  }`
                }
              >
                <Icon className="h-4 w-4 shrink-0" />
                <span>{item.label}</span>
              </NavLink>
            );
          })}
        </nav>
      </div>

      <div className="border-t border-slate-800 pt-4">
        <div className="rounded-xl bg-slate-800/70 p-3">
          <div className="flex items-center justify-between gap-2">
            <p className="truncate text-sm font-medium text-white">{user?.name}</p>
            <Badge variant={roleBadgeVariant} className="capitalize">
              {user?.role}
            </Badge>
          </div>
          <p className="mt-0.5 truncate text-xs text-slate-400">{user?.email}</p>
        </div>
        <button
          type="button"
          onClick={handleLogout}
          className="mt-3 w-full rounded-xl border border-slate-700 px-3 py-2 text-left text-xs font-medium text-slate-300 transition hover:bg-slate-800 hover:text-white"
        >
          Sign out
        </button>
      </div>
    </div>
  );

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900 lg:flex">
      <aside className="hidden lg:fixed lg:inset-y-0 lg:left-0 lg:block lg:w-64">
        {SidebarContent}
      </aside>

      {mobileMenuOpen && (
        <div className="fixed inset-0 z-40 flex lg:hidden">
          <div
            className="fixed inset-0 bg-slate-900/50"
            onClick={() => setMobileMenuOpen(false)}
            aria-hidden="true"
          />
          <aside className="relative z-10 w-64 max-w-[80vw]">{SidebarContent}</aside>
        </div>
      )}

      <div className="flex min-h-screen flex-1 flex-col lg:pl-64">
        <header className="sticky top-0 z-30 flex h-16 items-center justify-between border-b border-slate-200 bg-white/95 px-4 backdrop-blur-sm sm:px-6 lg:px-8">
          <div className="flex items-center gap-3">
            <button
              type="button"
              onClick={() => setMobileMenuOpen(true)}
              className="rounded-lg p-2 text-slate-600 hover:bg-slate-100 lg:hidden"
              aria-label="Open navigation menu"
            >
              <MenuIcon className="h-5 w-5" />
            </button>
            <div className="flex items-center gap-2">
              <span className="text-sm font-semibold text-slate-900">
                Online Certifications Tracker
              </span>
              <span className="hidden text-xs text-slate-400 sm:inline">•</span>
              <span className="hidden text-xs font-medium capitalize text-slate-500 sm:inline">
                {user?.role} Workspace
              </span>
            </div>
          </div>

          <div className="flex items-center gap-3">
            <Link
              to={`/${user?.role || 'student'}/profile`}
              className="flex items-center gap-2 rounded-full border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-100"
            >
              <span className="flex h-5 w-5 items-center justify-center rounded-full bg-indigo-600 text-[10px] font-bold text-white">
                {(user?.name || 'U').charAt(0).toUpperCase()}
              </span>
              <span className="hidden max-w-[140px] truncate sm:inline">{user?.name}</span>
            </Link>
            <button
              type="button"
              onClick={handleLogout}
              className="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-600 hover:bg-slate-100 hover:text-slate-900"
            >
              Logout
            </button>
          </div>
        </header>

        <main className="mx-auto w-full max-w-7xl flex-1 px-4 py-6 sm:px-6 lg:px-8">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
