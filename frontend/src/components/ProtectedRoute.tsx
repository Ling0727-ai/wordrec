import { Navigate } from 'react-router-dom'
import { Role } from '../api/client'
import { useAuth } from '../context/AuthContext'

export function ProtectedRoute({
  children,
  roles,
}: {
  children: React.ReactNode
  roles?: Role[]
}) {
  const { user, loading } = useAuth()

  if (loading) {
    return (
      <div className="container">
        <div className="empty-state">正在加载...</div>
      </div>
    )
  }

  if (!user) {
    return <Navigate to="/login" replace />
  }

  if (roles && !roles.includes(user.role)) {
    if (user.role === 'admin') return <Navigate to="/admin" replace />
    if (user.role === 'mini-admin') return <Navigate to="/teacher" replace />
    return <Navigate to="/" replace />
  }

  return <>{children}</>
}
