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
import { StudentDashboardPage } from './pages/student/StudentDashboardPage';
import { StudentCataloguePage } from './pages/student/StudentCataloguePage';
import { StudentCertificationsPage } from './pages/student/StudentCertificationsPage';
import { StudentEnrollmentDetailPage } from './pages/student/StudentEnrollmentDetailPage';
import { MentorDashboardPage } from './pages/mentor/MentorDashboardPage';
import { MentorStudentsPage } from './pages/mentor/MentorStudentsPage';
import { MentorStudentDetailPage } from './pages/mentor/MentorStudentDetailPage';
import { MentorVerificationCentrePage } from './pages/mentor/MentorVerificationCentrePage';
import { AdminDashboardPage } from './pages/admin/AdminDashboardPage';
import { AdminCertificationsPage } from './pages/admin/AdminCertificationsPage';
import { AdminEnrollmentsPage } from './pages/admin/AdminEnrollmentsPage';
import { AdminUsersPage } from './pages/admin/AdminUsersPage';
import { AdminMentorsPage } from './pages/admin/AdminMentorsPage';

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
                <Route index element={<StudentDashboardPage />} />
                <Route path="catalogue" element={<StudentCataloguePage />} />
                <Route path="certifications" element={<StudentCertificationsPage />} />
                <Route path="certifications/:id" element={<StudentEnrollmentDetailPage />} />
                <Route path="profile" element={<ProfilePage />} />
              </Route>
            </Route>

            <Route element={<ProtectedRoute allowedRoles={['mentor']} />}>
              <Route path="/mentor" element={<DashboardLayout />}>
                <Route index element={<MentorDashboardPage />} />
                <Route path="students" element={<MentorStudentsPage />} />
                <Route path="students/:id" element={<MentorStudentDetailPage />} />
                <Route path="verifications" element={<MentorVerificationCentrePage />} />
                <Route path="profile" element={<ProfilePage />} />
              </Route>
            </Route>

            <Route element={<ProtectedRoute allowedRoles={['admin']} />}>
              <Route path="/admin" element={<DashboardLayout />}>
                <Route index element={<AdminDashboardPage />} />
                <Route path="certifications" element={<AdminCertificationsPage />} />
                <Route path="enrollments" element={<AdminEnrollmentsPage />} />
                <Route path="users" element={<AdminUsersPage />} />
                <Route path="mentors" element={<AdminMentorsPage />} />
                <Route path="verifications" element={<MentorVerificationCentrePage />} />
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
