import { Activity, Bell, KeyRound, RotateCcw, Shield, Trash2, UserPlus, X } from 'lucide-react'
import { FormEvent, useEffect, useState } from 'react'
import { AdminSummary, apiRequest, LoginLogRow, Role, User } from '../api/client'
import { WebhookPanel } from '../components/WebhookPanel'

export function AdminPage() {
  const [tab, setTab] = useState<'users' | 'logs' | 'webhooks'>('users')
  const [summary, setSummary] = useState<AdminSummary | null>(null)
  const [users, setUsers] = useState<User[]>([])
  const [logs, setLogs] = useState<LoginLogRow[]>([])
  const [showCreate, setShowCreate] = useState(false)
  const [newUsername, setNewUsername] = useState('')
  const [newName, setNewName] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [newRole, setNewRole] = useState<Role>('user')
  const [creating, setCreating] = useState(false)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  const loadAll = async () => {
    const [sRes, uRes, lRes] = await Promise.all([
      apiRequest<AdminSummary>('/api/admin/summary'),
      apiRequest<User[]>('/api/admin/users'),
      apiRequest<LoginLogRow[]>('/api/admin/login-logs?limit=100'),
    ])
    if (sRes.ok && sRes.data) setSummary(sRes.data)
    if (uRes.ok && uRes.data) setUsers(uRes.data)
    if (lRes.ok && lRes.data) setLogs(lRes.data)
  }

  useEffect(() => {
    void loadAll()
  }, [])

  const createUser = async (e: FormEvent) => {
    e.preventDefault()
    setMsg('')
    setErr('')
    setCreating(true)
    const res = await apiRequest<User>('/api/admin/users', {
      method: 'POST',
      body: JSON.stringify({
        username: newUsername,
        name: newName,
        password: newPassword,
        role: newRole,
      }),
    })
    setCreating(false)
    if (res.ok && res.data) {
      setMsg(`已创建账号「${res.data.name}」(@${res.data.username})`)
      setNewUsername('')
      setNewName('')
      setNewPassword('')
      setNewRole('user')
      setShowCreate(false)
      void loadAll()
    } else {
      setErr(res.error || '创建用户失败')
    }
  }

  const updateRole = async (id: number, role: Role) => {
    setMsg('')
    setErr('')
    const res = await apiRequest(`/api/admin/users/${id}/role`, {
      method: 'PATCH',
      body: JSON.stringify({ role }),
    })
    if (res.ok) {
      setMsg('权限已更新')
      void loadAll()
    } else {
      setErr(res.error || '更新失败')
    }
  }

  const toggleStatus = async (u: User) => {
    setMsg('')
    setErr('')
    const res = await apiRequest(`/api/admin/users/${u.id}/status`, {
      method: 'PATCH',
      body: JSON.stringify({ is_active: !u.is_active }),
    })
    if (res.ok) {
      setMsg(u.is_active ? '账号已禁用' : '账号已启用')
      void loadAll()
    } else {
      setErr(res.error || '操作失败')
    }
  }

  const resetRecords = async (u: User) => {
    if (!window.confirm(`确定重置「${u.name}」的答题记录和错题本吗？此操作不可撤销。`)) return
    setMsg('')
    setErr('')
    const res = await apiRequest(`/api/admin/users/${u.id}/reset-records`, { method: 'POST' })
    if (res.ok) {
      setMsg(`已重置「${u.name}」的答题记录与错题本`)
    } else {
      setErr(res.error || '重置失败')
    }
  }

  const resetPassword = async (u: User) => {
    const newPassword = window.prompt(`为「${u.name}」(@${u.username}) 设置新密码（至少 6 位）：`)
    if (newPassword === null) return
    if (newPassword.length < 6) {
      setErr('新密码长度至少 6 位')
      return
    }
    setMsg('')
    setErr('')
    const res = await apiRequest(`/api/admin/users/${u.id}/reset-password`, {
      method: 'POST',
      body: JSON.stringify({ new_password: newPassword }),
    })
    if (res.ok) {
      setMsg(`已重置「${u.name}」的密码`)
    } else {
      setErr(res.error || '重置密码失败')
    }
  }

  const deleteUser = async (u: User) => {
    if (!window.confirm(`确定永久删除账号「${u.name}」(@${u.username}) 吗？此操作不可撤销。`)) return
    setMsg('')
    setErr('')
    const res = await apiRequest(`/api/admin/users/${u.id}`, { method: 'DELETE' })
    if (res.ok) {
      setMsg(`已删除账号「${u.name}」`)
      void loadAll()
    } else {
      setErr(res.error || '删除失败')
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">系统管理后台</h1>
          <p className="page-subtitle">统一管理老师与学生账号、权限、重置记录与登录监控（不展示具体答题详情）</p>
        </div>
        <button
          className="btn btn-primary"
          onClick={() => {
            setTab('users')
            setShowCreate((v) => !v)
            setErr('')
          }}
        >
          {showCreate ? <X size={15} /> : <UserPlus size={15} />}
          {showCreate ? '收起表单' : '创建用户'}
        </button>
      </div>

      <div className="grid-4" style={{ marginBottom: 20 }}>
        <div className="stat-card">
          <div className="stat-label">总账号数</div>
          <div className="stat-value">{summary?.total_users ?? 0}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">学生 / 老师</div>
          <div className="stat-value">
            {summary?.student_count ?? 0} / {summary?.teacher_count ?? 0}
          </div>
        </div>
        <div className="stat-card">
          <div className="stat-label">24h 登录次数</div>
          <div className="stat-value">{summary?.total_logins_24h ?? 0}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">24h 失败登录</div>
          <div className="stat-value" style={{ color: (summary?.failed_logins_24h ?? 0) > 0 ? 'var(--danger)' : undefined }}>
            {summary?.failed_logins_24h ?? 0}
          </div>
        </div>
      </div>

      <div className="tabs">
        <button className={`tab-btn ${tab === 'users' ? 'active' : ''}`} onClick={() => setTab('users')}>
          <Shield size={14} style={{ marginRight: 5, verticalAlign: '-2px' }} />
          用户与权限
        </button>
        <button className={`tab-btn ${tab === 'logs' ? 'active' : ''}`} onClick={() => setTab('logs')}>
          <Activity size={14} style={{ marginRight: 5, verticalAlign: '-2px' }} />
          登录监控
        </button>
        <button className={`tab-btn ${tab === 'webhooks' ? 'active' : ''}`} onClick={() => setTab('webhooks')}>
          <Bell size={14} style={{ marginRight: 5, verticalAlign: '-2px' }} />
          Webhook / Telegram
        </button>
      </div>

      {err && <div className="alert alert-error">{err}</div>}
      {msg && <div className="alert alert-success">{msg}</div>}

      {tab === 'users' ? (
        <>
          {showCreate && (
            <div className="card" style={{ marginBottom: 16 }}>
              <h3 style={{ margin: '0 0 14px', fontSize: 16 }}>创建新用户（无需邀请码）</h3>
              <form onSubmit={createUser}>
                <div className="grid-2" style={{ gap: 12 }}>
                  <div className="field" style={{ marginBottom: 0 }}>
                    <label>登录账号</label>
                    <input
                      className="input"
                      value={newUsername}
                      onChange={(e) => setNewUsername(e.target.value)}
                      placeholder="3-32 位字符，如 teacher1"
                      required
                    />
                  </div>
                  <div className="field" style={{ marginBottom: 0 }}>
                    <label>显示姓名</label>
                    <input
                      className="input"
                      value={newName}
                      onChange={(e) => setNewName(e.target.value)}
                      placeholder="例如：李老师"
                      required
                    />
                  </div>
                  <div className="field" style={{ marginBottom: 0 }}>
                    <label>初始密码</label>
                    <input
                      className="input"
                      type="password"
                      value={newPassword}
                      onChange={(e) => setNewPassword(e.target.value)}
                      placeholder="至少 6 位"
                      required
                    />
                  </div>
                  <div className="field" style={{ marginBottom: 0 }}>
                    <label>角色权限</label>
                    <select
                      className="select"
                      value={newRole}
                      onChange={(e) => setNewRole(e.target.value as Role)}
                    >
                      <option value="user">学生 (user)</option>
                      <option value="mini-admin">老师 (mini-admin)</option>
                      <option value="admin">管理员 (admin)</option>
                    </select>
                  </div>
                </div>
                <div style={{ marginTop: 14, display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
                  <button type="button" className="btn btn-outline" onClick={() => setShowCreate(false)}>
                    取消
                  </button>
                  <button type="submit" className="btn btn-primary" disabled={creating}>
                    <UserPlus size={15} />
                    {creating ? '创建中...' : '确认创建'}
                  </button>
                </div>
              </form>
            </div>
          )}

          <div className="card">
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>ID</th>
                    <th>账号 / 用户名</th>
                    <th>权限角色</th>
                    <th>状态</th>
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  {users.map((u) => (
                    <tr key={u.id}>
                      <td style={{ color: 'var(--text-muted)', fontSize: 12 }}>{u.id}</td>
                      <td>
                        <div style={{ fontWeight: 600 }}>{u.name}</div>
                        <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>@{u.username}</div>
                      </td>
                      <td>
                        <select
                          className="select"
                          style={{ minWidth: 170, width: 'auto', padding: '6px 10px' }}
                          value={u.role}
                          onChange={(e) => updateRole(u.id, e.target.value as Role)}
                        >
                          <option value="user">学生 (user)</option>
                          <option value="mini-admin">老师 (mini-admin)</option>
                          <option value="admin">管理员 (admin)</option>
                        </select>
                      </td>
                      <td>
                        {u.is_active ? (
                          <span className="badge badge-green">正常</span>
                        ) : (
                          <span className="badge badge-red">已禁用</span>
                        )}
                      </td>
                      <td>
                        <div className="row-actions">
                          <button className="btn btn-outline btn-sm" onClick={() => toggleStatus(u)}>
                            {u.is_active ? '禁用' : '启用'}
                          </button>
                          <button className="btn btn-outline btn-sm" onClick={() => void resetPassword(u)}>
                            <KeyRound size={13} />
                            重置密码
                          </button>
                          <button className="btn btn-danger btn-sm" onClick={() => resetRecords(u)}>
                            <RotateCcw size={13} />
                            重置记录
                          </button>
                          <button
                            className="btn btn-outline btn-sm"
                            style={{ color: 'var(--danger)' }}
                            onClick={() => void deleteUser(u)}
                            title="删除用户"
                          >
                            <Trash2 size={13} />
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </>
      ) : tab === 'webhooks' ? (
        <WebhookPanel
          apiBase="/api/admin/webhooks"
          description="管理全站及各老师配置的 Telegram Bot / HTTP Webhook 通知通道。"
        />
      ) : (
        <div className="card">
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>时间</th>
                  <th>账号</th>
                  <th>角色</th>
                  <th>结果</th>
                  <th>原因</th>
                  <th>IP</th>
                </tr>
              </thead>
              <tbody>
                {logs.map((l) => (
                  <tr key={l.id}>
                    <td style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                      {new Date(l.created_at).toLocaleString()}
                    </td>
                    <td style={{ fontWeight: 600 }}>{l.username || '-'}</td>
                    <td>{l.role || '-'}</td>
                    <td>
                      {l.success ? (
                        <span className="badge badge-green">成功</span>
                      ) : (
                        <span className="badge badge-red">失败</span>
                      )}
                    </td>
                    <td className="mono" style={{ fontSize: 12 }}>
                      {l.reason}
                    </td>
                    <td className="mono" style={{ fontSize: 12 }}>
                      {l.ip || '-'}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  )
}
