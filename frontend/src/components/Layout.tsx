import { AlertCircle, GraduationCap, Home, LogOut, Search, Shield, Users } from 'lucide-react'
import { Link, NavLink, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

const roleLabelMap: Record<string, string> = {
  user: '学生',
  'mini-admin': '老师',
  admin: '管理员',
}

export function Layout({ children }: { children: React.ReactNode }) {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  return (
    <div className="app-shell">
      <header className="topbar">
        <div className="topbar-inner">
          <Link to="/" className="brand">
            <span className="brand-badge">
              <img src="/icon.webp" alt="词迹 WordRec" className="brand-icon-img" />
            </span>
            <span>词迹 WordRec</span>
          </Link>

          {user && (
            <nav className="nav-links">
              {user.role === 'user' && (
                <>
                  <NavLink to="/" end className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
                    <Home size={15} />
                    学习主页
                  </NavLink>
                  <NavLink to="/study" className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
                    <GraduationCap size={15} />
                    背单词
                  </NavLink>
                  <NavLink to="/mistakes" className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
                    <AlertCircle size={15} />
                    错题本
                  </NavLink>
                  <NavLink to="/words" className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
                    <Search size={15} />
                    所有单词
                  </NavLink>
                </>
              )}
              {(user.role === 'mini-admin' || user.role === 'admin') && (
                <NavLink to="/teacher" className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
                  <Users size={15} />
                  老师工作台
                </NavLink>
              )}
              {user.role === 'admin' && (
                <NavLink to="/admin" className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
                  <Shield size={15} />
                  系统管理
                </NavLink>
              )}
            </nav>
          )}

          {user && (
            <div className="user-area">
              <span className={`role-pill ${user.role}`}>{roleLabelMap[user.role] || user.role}</span>
              <span className="user-name">{user.name}</span>
              <button className="btn btn-outline btn-sm" onClick={handleLogout}>
                <LogOut size={14} />
                退出
              </button>
            </div>
          )}
        </div>
      </header>

      <main className="container">{children}</main>

      {user && (
        <nav className="mobile-bottom-nav" aria-label="移动端导航">
          {user.role === 'user' && (
            <>
              <NavLink to="/" end className={({ isActive }) => `mobile-nav-item ${isActive ? 'active' : ''}`}>
                <Home size={20} />
                <span>主页</span>
              </NavLink>
              <NavLink to="/study" className={({ isActive }) => `mobile-nav-item ${isActive ? 'active' : ''}`}>
                <GraduationCap size={20} />
                <span>背单词</span>
              </NavLink>
              <NavLink to="/mistakes" className={({ isActive }) => `mobile-nav-item ${isActive ? 'active' : ''}`}>
                <AlertCircle size={20} />
                <span>错题本</span>
              </NavLink>
              <NavLink to="/words" className={({ isActive }) => `mobile-nav-item ${isActive ? 'active' : ''}`}>
                <Search size={20} />
                <span>词库</span>
              </NavLink>
            </>
          )}
          {(user.role === 'mini-admin' || user.role === 'admin') && (
            <NavLink to="/teacher" className={({ isActive }) => `mobile-nav-item ${isActive ? 'active' : ''}`}>
              <Users size={20} />
              <span>老师端</span>
            </NavLink>
          )}
          {user.role === 'admin' && (
            <NavLink to="/admin" className={({ isActive }) => `mobile-nav-item ${isActive ? 'active' : ''}`}>
              <Shield size={20} />
              <span>管理端</span>
            </NavLink>
          )}
        </nav>
      )}
    </div>
  )
}
