import { Navigate, Route, Routes } from 'react-router-dom'
import { Layout } from './components/Layout'
import { ProtectedRoute } from './auth/ProtectedRoute'
import { homeForRole, useAuth } from './auth/AuthContext'
import { FullPageSpinner } from './components/ui'
import LoginPage from './pages/LoginPage'
import NotFoundPage from './pages/NotFoundPage'
import DashboardPage from './pages/admin/DashboardPage'
import HallsPage from './pages/admin/HallsPage'
import ExamsPage from './pages/admin/ExamsPage'
import ExamDetailPage from './pages/admin/ExamDetailPage'
import ChartPage from './pages/ChartPage'
import AuditPage from './pages/admin/AuditPage'
import MySeatPage from './pages/student/MySeatPage'
import AssignmentsPage from './pages/invigilator/AssignmentsPage'

function RootRedirect() {
  const { user, loading } = useAuth()
  if (loading) return <FullPageSpinner label="Loading…" />
  if (!user) return <Navigate to="/login" replace />
  return <Navigate to={homeForRole(user.role)} replace />
}

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<RootRedirect />} />
      <Route path="/login" element={<LoginPage />} />

      <Route
        element={
          <ProtectedRoute roles={['coe_admin']}>
            <Layout />
          </ProtectedRoute>
        }
      >
        <Route path="/admin" element={<DashboardPage />} />
        <Route path="/admin/halls" element={<HallsPage />} />
        <Route path="/admin/exams" element={<ExamsPage />} />
        <Route path="/admin/exams/:id" element={<ExamDetailPage />} />
        <Route path="/admin/exams/:id/chart" element={<ChartPage />} />
        <Route path="/admin/audit" element={<AuditPage />} />
      </Route>

      <Route
        element={
          <ProtectedRoute roles={['student']}>
            <Layout />
          </ProtectedRoute>
        }
      >
        <Route path="/seats" element={<MySeatPage />} />
      </Route>

      <Route
        element={
          <ProtectedRoute roles={['invigilator']}>
            <Layout />
          </ProtectedRoute>
        }
      >
        <Route path="/invigilator" element={<AssignmentsPage />} />
        <Route path="/invigilator/exams/:id/chart" element={<ChartPage />} />
      </Route>

      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  )
}
