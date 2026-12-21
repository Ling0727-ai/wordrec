import { FormEvent, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export function LoginPage() {
  const { login, register } = useAuth()
  const navigate = useNavigate()
  const [tab, setTab] = useState<'login' | 'register'>('login')
  const [username, setUsername] = useState('')
  const [name, setName] = useState('')
  const [password, setPassword] = useState('')
  const [inviteCode, setInviteCode] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const redirectByRole = (role: string) => {
    if (role === 'admin') navigate('/admin')
    else if (role === 'mini-admin') navigate('/teacher')
    else navigate('/')
  }

  const handleLogin = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setSubmitting(true)
    const res = await login(username, password)
    setSubmitting(false)
    if (res.ok && res.user) {
      redirectByRole(res.user.role)
    } else {
      setError(res.error || '登录失败')
    }
  }

  const handleRegister = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setSubmitting(true)
    const res = await register({
      username,
      name,
      password,
      invite_code: inviteCode,
    })
    setSubmitting(false)
    if (res.ok && res.user) {
      redirectByRole(res.user.role)
    } else {
      setError(res.error || '注册失败')
    }
  }

  return (
    <div className="auth-page">
      <div className="auth-card">
        <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 8 }}>
          <span className="brand-badge">
            <img src="/icon.webp" alt="词迹 WordRec" className="brand-icon-img" />
          </span>
          <div>
            <div style={{ fontSize: 19, fontWeight: 700, letterSpacing: '-0.02em' }}>词迹 WordRec</div>
            <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>学生与老师统一登录入口</div>
          </div>
        </div>

        <div className="tabs" style={{ width: '100%', marginTop: 18 }}>
          <button
            type="button"
            className={`tab-btn ${tab === 'login' ? 'active' : ''}`}
            style={{ flex: 1 }}
            onClick={() => {
              setTab('login')
              setError('')
            }}
          >
            登录
          </button>
          <button
            type="button"
            className={`tab-btn ${tab === 'register' ? 'active' : ''}`}
            style={{ flex: 1 }}
            onClick={() => {
              setTab('register')
              setError('')
            }}
          >
            邀请码注册
          </button>
        </div>

        {error && <div className="alert alert-error">{error}</div>}

        {tab === 'login' ? (
          <form onSubmit={handleLogin}>
            <div className="field">
              <label>账号名</label>
              <input
                className="input"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="请输入账号名"
                required
              />
            </div>
            <div className="field">
              <label>密码</label>
              <input
                className="input"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="请输入密码"
                required
              />
            </div>
            <button type="submit" className="btn btn-primary" style={{ width: '100%' }} disabled={submitting}>
              {submitting ? '正在登录...' : '登录'}
            </button>
          </form>
        ) : (
          <form onSubmit={handleRegister}>
            <div className="field">
              <label>账号名（用于登录）</label>
              <input
                className="input"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="3-32 位字符（字母、数字、下划线）"
                required
              />
            </div>
            <div className="field">
              <label>用户名（显示昵称）</label>
              <input
                className="input"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="例如：张三"
                required
              />
            </div>
            <div className="field">
              <label>密码</label>
              <input
                className="input"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="至少 6 位"
                required
              />
            </div>
            <div className="field">
              <label>邀请码（12 小时内有效，单次使用）</label>
              <input
                className="input mono"
                value={inviteCode}
                onChange={(e) => setInviteCode(e.target.value.toUpperCase())}
                placeholder="向老师获取 8 位邀请码"
                required
              />
            </div>
            <button type="submit" className="btn btn-primary" style={{ width: '100%' }} disabled={submitting}>
              {submitting ? '正在注册...' : '注册并进入'}
            </button>
          </form>
        )}

        <div style={{ marginTop: 18, fontSize: 12, color: 'var(--text-muted)', textAlign: 'center' }}>
          管理员账号也通过上方入口登录，登录后将自动进入管理后台
        </div>
      </div>
    </div>
  )
}
