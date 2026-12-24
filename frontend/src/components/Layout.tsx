import { AlertCircle, GraduationCap, Home, KeyRound, LogOut, Search, Shield, Users, X } from 'lucide-react'
import { FormEvent, useState } from 'react'
import { Link, NavLink, useNavigate } from 'react-router-dom'
import { apiRequest } from '../api/client'
import { useAuth } from '../context/AuthContext'

const roleLabelMap: Record<string, string> = {
  user: '学生',
  'mini-admin': '老师',
  admin: '管理员',
}

export function Layout({ children }: { children: React.ReactNode }) {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const [showPwd, setShowPwd] = useState(false)
  const [oldPwd, setOldPwd] = useState('')
  const [newPwd, setNewPwd] = useState('')
  const [pwdMsg, setPwdMsg] = useState('')
  const [pwdErr, setPwdErr] = useState('')
  const [pwdSaving, setPwdSaving] = useState(false)

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  const handleChangePwd = async (e: FormEvent) => {
    e.preventDefault()
    setPwdMsg('')
    setPwdErr('')
    setPwdSaving(true)
    const res = await apiRequest('/api/auth/change-password', {
      method: 'POST',
      body: JSON.stringify({ old_password: oldPwd, new_password: newPwd }),
    })
    setPwdSaving(false)
    if (res.ok) {
      setPwdMsg('密码已修改成功')
      setOldPwd('')
      setNewPwd('')
    } else {
      setPwdErr(res.error || '修改密码失败')
    }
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
                <>
                  <NavLink to="/teacher" className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
                    <Users size={15} />
                    老师工作台
                  </NavLink>
                  <NavLink to="/words" className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
                    <Search size={15} />
                    词库管理
                  </NavLink>
                </>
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
              <button
                className="btn btn-outline btn-sm"
                onClick={() => {
                  setPwdMsg('')
                  setPwdErr('')
                  setShowPwd((v) => !v)
                }}
                title="修改密码"
              >
                <KeyRound size={14} />
                改密
              </button>
              <button className="btn btn-outline btn-sm" onClick={handleLogout}>
                <LogOut size={14} />
                退出
              </button>
            </div>
          )}
        </div>
      </header>

      <main className="container">
        {showPwd && user && (
          <div className="card" style={{ marginBottom: 16 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 10 }}>
              <h3 style={{ margin: 0, fontSize: 15 }}>修改登录密码</h3>
              <button type="button" className="btn btn-outline btn-sm" onClick={() => setShowPwd(false)}>
                <X size={14} />
                关闭
              </button>
            </div>
            {pwdErr && <div className="alert alert-error">{pwdErr}</div>}
            {pwdMsg && <div className="alert alert-success">{pwdMsg}</div>}
            <form onSubmit={handleChangePwd} style={{ display: 'flex', gap: 10, flexWrap: 'wrap', alignItems: 'flex-end' }}>
              <div className="field" style={{ marginBottom: 0, flex: '1 1 180px' }}>
                <label>原密码</label>
                <input
                  className="input"
                  type="password"
                  value={oldPwd}
                  onChange={(e) => setOldPwd(e.target.value)}
                  required
                />
              </div>
              <div className="field" style={{ marginBottom: 0, flex: '1 1 180px' }}>
                <label>新密码（至少 6 位）</label>
                <input
                  className="input"
                  type="password"
                  value={newPwd}
                  onChange={(e) => setNewPwd(e.target.value)}
                  minLength={6}
                  required
                />
              </div>
              <button type="submit" className="btn btn-primary" disabled={pwdSaving}>
                {pwdSaving ? '保存中...' : '确认修改'}
              </button>
            </form>
          </div>
        )}
        {children}
      </main>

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
            <>
              <NavLink to="/teacher" className={({ isActive }) => `mobile-nav-item ${isActive ? 'active' : ''}`}>
                <Users size={20} />
                <span>老师端</span>
              </NavLink>
              <NavLink to="/words" className={({ isActive }) => `mobile-nav-item ${isActive ? 'active' : ''}`}>
                <Search size={20} />
                <span>词库</span>
              </NavLink>
            </>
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
