import { Bell, Send, Trash2 } from 'lucide-react'
import { FormEvent, useCallback, useEffect, useState } from 'react'
import { apiRequest, WebhookConfig } from '../api/client'

const WEBHOOK_EVENTS = [
  { key: 'assignment_created', label: '新任务下发' },
  { key: 'daily_task_generated', label: '自动每日任务生成' },
  { key: 'invite_generated', label: '批量邀请码生成' },
]

interface WebhookPanelProps {
  apiBase: '/api/teacher/webhooks' | '/api/admin/webhooks'
  description?: string
}

export function WebhookPanel({ apiBase, description }: WebhookPanelProps) {
  const [webhooks, setWebhooks] = useState<WebhookConfig[]>([])
  const [whName, setWhName] = useState('')
  const [whChannel, setWhChannel] = useState<'telegram' | 'generic'>('telegram')
  const [whUrl, setWhUrl] = useState('')
  const [whToken, setWhToken] = useState('')
  const [whChatId, setWhChatId] = useState('')
  const [whEvents, setWhEvents] = useState<string[]>(['assignment_created', 'daily_task_generated'])
  const [submitting, setSubmitting] = useState(false)
  const [testingId, setTestingId] = useState<number | null>(null)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  const load = useCallback(async () => {
    const res = await apiRequest<WebhookConfig[]>(apiBase)
    if (res.ok && res.data) setWebhooks(res.data)
  }, [apiBase])

  useEffect(() => {
    void load()
  }, [load])

  const toggleEvent = (key: string) => {
    setWhEvents((prev) => (prev.includes(key) ? prev.filter((x) => x !== key) : [...prev, key]))
  }

  const handleCreate = async (e: FormEvent) => {
    e.preventDefault()
    setMsg('')
    setErr('')
    setSubmitting(true)
    const res = await apiRequest<WebhookConfig>(apiBase, {
      method: 'POST',
      body: JSON.stringify({
        name: whName,
        channel: whChannel,
        url: whChannel === 'generic' ? whUrl : '',
        bot_token: whChannel === 'telegram' ? whToken : '',
        chat_id: whChannel === 'telegram' ? whChatId : '',
        events: whEvents,
      }),
    })
    setSubmitting(false)
    if (res.ok && res.data) {
      setMsg(`已添加「${res.data.name}」，可点击「测试」验证连通性`)
      setWhName('')
      setWhUrl('')
      setWhToken('')
      setWhChatId('')
      void load()
    } else {
      setErr(res.error || '添加失败')
    }
  }

  const handleToggle = async (w: WebhookConfig) => {
    setMsg('')
    setErr('')
    const res = await apiRequest(`${apiBase}/${w.id}`, {
      method: 'PATCH',
      body: JSON.stringify({ is_active: !w.is_active }),
    })
    if (res.ok) {
      setMsg(w.is_active ? '已暂停' : '已启用')
      void load()
    } else {
      setErr(res.error || '操作失败')
    }
  }

  const handleTest = async (w: WebhookConfig) => {
    setMsg('')
    setErr('')
    setTestingId(w.id)
    const res = await apiRequest(`${apiBase}/${w.id}/test`, { method: 'POST' })
    setTestingId(null)
    if (res.ok) {
      setMsg(`测试消息已发送到「${w.name}」`)
    } else {
      setErr(res.error || '发送测试消息失败')
    }
  }

  const handleDelete = async (id: number) => {
    if (!window.confirm('确定删除该 Webhook 配置吗？')) return
    setMsg('')
    setErr('')
    const res = await apiRequest(`${apiBase}/${id}`, { method: 'DELETE' })
    if (res.ok) {
      setMsg('已删除')
      setWebhooks((prev) => prev.filter((x) => x.id !== id))
    } else {
      setErr(res.error || '删除失败')
    }
  }

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
      {err && <div className="alert alert-error">{err}</div>}
      {msg && <div className="alert alert-success">{msg}</div>}

      <div className="card">
        <h3 style={{ margin: '0 0 6px', fontSize: 16 }}>配置 Telegram Bot / Webhook 通知</h3>
        <p style={{ margin: '0 0 14px', fontSize: 13, color: 'var(--text-muted)' }}>
          {description ||
            '支持接入 Telegram Bot（在 @BotFather 创建机器人获取 Token，并填入接收消息的 Chat ID）或任意兼容 JSON 的 HTTP Webhook。'}
        </p>
        <form onSubmit={handleCreate}>
          <div className="grid-2" style={{ marginBottom: 12 }}>
            <div className="field" style={{ marginBottom: 0 }}>
              <label>名称</label>
              <input
                className="input"
                value={whName}
                onChange={(e) => setWhName(e.target.value)}
                placeholder="例如：我的 Telegram 通知 Bot"
                required
              />
            </div>
            <div className="field" style={{ marginBottom: 0 }}>
              <label>通道类型</label>
              <select
                className="select"
                value={whChannel}
                onChange={(e) => setWhChannel(e.target.value as 'telegram' | 'generic')}
              >
                <option value="telegram">Telegram Bot</option>
                <option value="generic">通用 Webhook (POST JSON)</option>
              </select>
            </div>
          </div>

          {whChannel === 'telegram' ? (
            <div className="grid-2" style={{ marginBottom: 12 }}>
              <div className="field" style={{ marginBottom: 0 }}>
                <label>Telegram Bot Token</label>
                <input
                  className="input mono"
                  type="password"
                  value={whToken}
                  onChange={(e) => setWhToken(e.target.value)}
                  placeholder="123456789:AAH..."
                  required
                />
              </div>
              <div className="field" style={{ marginBottom: 0 }}>
                <label>Chat ID</label>
                <input
                  className="input mono"
                  value={whChatId}
                  onChange={(e) => setWhChatId(e.target.value)}
                  placeholder="例如：123456789 或 -100..."
                  required
                />
              </div>
            </div>
          ) : (
            <div className="field" style={{ marginBottom: 12 }}>
              <label>Webhook URL</label>
              <input
                className="input mono"
                type="url"
                value={whUrl}
                onChange={(e) => setWhUrl(e.target.value)}
                placeholder="https://example.com/webhook"
                required
              />
            </div>
          )}

          <div className="field">
            <label>订阅事件</label>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 12 }}>
              {WEBHOOK_EVENTS.map((ev) => (
                <label
                  key={ev.key}
                  style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 13, cursor: 'pointer' }}
                >
                  <input
                    type="checkbox"
                    checked={whEvents.includes(ev.key)}
                    onChange={() => toggleEvent(ev.key)}
                  />
                  {ev.label}
                </label>
              ))}
            </div>
          </div>

          <button type="submit" className="btn btn-primary" disabled={submitting || !whEvents.length}>
            <Bell size={15} />
            {submitting ? '保存中...' : '保存配置'}
          </button>
        </form>
      </div>

      <div className="card">
        <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>已配置通道</h3>
        {!webhooks.length ? (
          <div className="empty-state">暂无通知通道配置</div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>名称</th>
                  <th>类型</th>
                  <th>目标</th>
                  <th>事件</th>
                  <th>状态</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {webhooks.map((w) => (
                  <tr key={w.id}>
                    <td style={{ fontWeight: 600 }}>{w.name}</td>
                    <td>
                      {w.channel === 'telegram' ? (
                        <span className="badge badge-blue">Telegram</span>
                      ) : (
                        <span className="badge badge-gray">Webhook</span>
                      )}
                    </td>
                    <td className="mono" style={{ fontSize: 12 }}>
                      {w.channel === 'telegram' ? `Chat ${w.chat_id} (${w.bot_token_masked})` : w.url}
                    </td>
                    <td style={{ fontSize: 12 }}>
                      {w.events.map((ek) => WEBHOOK_EVENTS.find((x) => x.key === ek)?.label || ek).join('、')}
                    </td>
                    <td>
                      {w.is_active ? (
                        <span className="badge badge-green">启用</span>
                      ) : (
                        <span className="badge badge-gray">暂停</span>
                      )}
                    </td>
                    <td>
                      <div className="row-actions">
                        <button
                          type="button"
                          className="btn btn-outline btn-sm"
                          disabled={testingId === w.id}
                          onClick={() => void handleTest(w)}
                        >
                          <Send size={13} />
                          {testingId === w.id ? '发送中' : '测试'}
                        </button>
                        <button type="button" className="btn btn-outline btn-sm" onClick={() => void handleToggle(w)}>
                          {w.is_active ? '暂停' : '启用'}
                        </button>
                        <button
                          type="button"
                          className="btn btn-outline btn-sm"
                          style={{ color: 'var(--danger)' }}
                          onClick={() => void handleDelete(w.id)}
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
        )}
      </div>
    </div>
  )
}
