import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { Layout } from './components/Layout'
import { ProtectedRoute } from './components/ProtectedRoute'
import { AuthProvider, useAuth } from './context/AuthContext'
import { AdminPage } from './pages/AdminPage'
import { LoginPage } from './pages/LoginPage'
import { MistakesPage } from './pages/MistakesPage'
import { StudentHome } from './pages/StudentHome'
import { StudyPage } from './pages/StudyPage'
import { TeacherPage } from './pages/TeacherPage'
import { WordsPage } from './pages/WordsPage'

function HomeSwitch() {
  const { user, loading } = useAuth()
  if (loading) return <div className="container empty-state">正在加载...</div>
  if (!user) return <Navigate to="/login" replace />
  if (user.role === 'admin') return <Navigate to="/admin" replace />
  if (user.role === 'mini-admin') return <Navigate to="/teacher" replace />
  return (
    <Layout>
      <StudentHome />
    </Layout>
  )
}

export default function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/" element={<HomeSwitch />} />
          <Route
            path="/study"
            element={
              <ProtectedRoute roles={['user']}>
                <Layout>
                  <StudyPage />
                </Layout>
              </ProtectedRoute>
            }
          />
          <Route
            path="/mistakes"
            element={
              <ProtectedRoute roles={['user']}>
                <Layout>
                  <MistakesPage />
                </Layout>
              </ProtectedRoute>
            }
          />
          <Route
            path="/words"
            element={
              <ProtectedRoute roles={['user', 'mini-admin', 'admin']}>
                <Layout>
                  <WordsPage />
                </Layout>
              </ProtectedRoute>
            }
          />
          <Route
            path="/teacher"
            element={
              <ProtectedRoute roles={['mini-admin', 'admin']}>
                <Layout>
                  <TeacherPage />
                </Layout>
              </ProtectedRoute>
            }
          />
          <Route
            path="/admin"
            element={
              <ProtectedRoute roles={['admin']}>
                <Layout>
                  <AdminPage />
                </Layout>
              </ProtectedRoute>
            }
          />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  )
}
