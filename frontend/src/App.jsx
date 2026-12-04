import { BrowserRouter, Route, Routes } from 'react-router-dom';
import { AuthProvider } from './context/AuthContext';
import { ToastProvider } from './context/ToastContext';
import {
  GuestOnlyRoute,
  ProtectedRoute,
  RoleRedirect,
} from './components/ProtectedRoute';
import { DashboardLayout } from './layouts/DashboardLayout';
import { LoginPage } from './pages/LoginPage';
import { RegisterPage } from './pages/RegisterPage';
import { ProfilePage } from './pages/ProfilePage';
import { NotFoundPage } from './pages/NotFoundPage';
import { Card } from './components/ui/Card';

function RoleHomeStub({ title }) {
  return (
    <Card>
      <h1 className="text-xl font-semibold text-slate-900">{title}</h1>
      <p className="mt-1 text-sm text-slate-500">
        Connected and authenticated. Dashboard modules loading in Stage 10.
      </p>
    </Card>
  );
}

export default function App() {
  return (
    <ToastProvider>
      <AuthProvider>
        <BrowserRouter>
          <Routes>
            <Route path="/" element={<RoleRedirect />} />

            <Route element={<GuestOnlyRoute />}>
              <Route path="/login" element={<LoginPage />} />
              <Route path="/register" element={<RegisterPage />} />
            </Route>

            <Route element={<ProtectedRoute allowedRoles={['student']} />}>
              <Route path="/student" element={<DashboardLayout />}>
                <Route index element={<RoleHomeStub title="Student Dashboard" />} />
                <Route path="catalogue" element={<RoleHomeStub title="Certification Catalogue" />} />
                <Route path="certifications" element={<RoleHomeStub title="My Certifications" />} />
                <Route path="profile" element={<ProfilePage />} />
              </Route>
            </Route>

            <Route element={<ProtectedRoute allowedRoles={['mentor']} />}>
              <Route path="/mentor" element={<DashboardLayout />}>
                <Route index element={<RoleHomeStub title="Mentor Dashboard" />} />
                <Route path="students" element={<RoleHomeStub title="Assigned Students" />} />
                <Route path="verifications" element={<RoleHomeStub title="Verification Centre" />} />
                <Route path="profile" element={<ProfilePage />} />
              </Route>
            </Route>

            <Route element={<ProtectedRoute allowedRoles={['admin']} />}>
              <Route path="/admin" element={<DashboardLayout />}>
                <Route index element={<RoleHomeStub title="Admin Dashboard" />} />
                <Route path="certifications" element={<RoleHomeStub title="Certification Administration" />} />
                <Route path="users" element={<RoleHomeStub title="User Administration" />} />
                <Route path="mentors" element={<RoleHomeStub title="Mentor Administration" />} />
                <Route path="verifications" element={<RoleHomeStub title="Verification Queue" />} />
                <Route path="profile" element={<ProfilePage />} />
              </Route>
            </Route>

            <Route path="*" element={<NotFoundPage />} />
          </Routes>
        </BrowserRouter>
      </AuthProvider>
    </ToastProvider>
  );
}
