import { Bell, CheckCircle2, ExternalLink, Search, Send, Sparkles, Trash2 } from 'lucide-react'
import { FormEvent, useCallback, useEffect, useState } from 'react'
import { apiRequest, WebhookConfig } from '../api/client'

const WEBHOOK_EVENTS = [
  { key: 'assignment_created', label: '新任务下发' },
  { key: 'daily_task_generated', label: '自动每日任务生成' },
  { key: 'invite_generated', label: '批量邀请码生成' },
]

interface TelegramChatOption {
  chat_id: string
  title: string
  type: string
  username?: string
}

interface DiscoverTelegramChatsResult {
  bot_username: string
  bot_name: string
  start_url?: string
  chats: TelegramChatOption[]
}

interface InitTelegramBotResult {
  bot_username: string
  bot_name: string
  start_url: string
  message: string
}

interface WebhookPanelProps {
  apiBase: '/api/teacher/webhooks' | '/api/admin/webhooks'
  description?: string
}

function chatTypeLabel(typ: string) {
  switch (typ) {
    case 'private':
      return '私聊'
    case 'group':
    case 'supergroup':
      return '群组'
    case 'channel':
      return '频道'
    default:
      return typ
  }
}

export function WebhookPanel({ apiBase, description }: WebhookPanelProps) {
  const [webhooks, setWebhooks] = useState<WebhookConfig[]>([])
  const [whName, setWhName] = useState('')
  const [whChannel, setWhChannel] = useState<'telegram' | 'generic'>('telegram')
  const [whUrl, setWhUrl] = useState('')
  const [whToken, setWhToken] = useState('')
  const [whChatId, setWhChatId] = useState('')
  const [whEvents, setWhEvents] = useState<string[]>(['assignment_created', 'daily_task_generated'])
  const [discovering, setDiscovering] = useState(false)
  const [initializing, setInitializing] = useState(false)
  const [botInfo, setBotInfo] = useState<{ username: string; name: string; startUrl?: string } | null>(null)
  const [discoveredChats, setDiscoveredChats] = useState<TelegramChatOption[] | null>(null)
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

  const handleInitBot = async () => {
    setMsg('')
    setErr('')
    if (!whToken.trim()) {
      setErr('请先填入 @BotFather 生成的 HTTP API Token')
      return
    }
    setInitializing(true)
    const res = await apiRequest<InitTelegramBotResult>(`${apiBase}/telegram/init`, {
      method: 'POST',
      body: JSON.stringify({ bot_token: whToken }),
    })
    setInitializing(false)
    if (res.ok && res.data) {
      setBotInfo({
        username: res.data.bot_username,
        name: res.data.bot_name,
        startUrl: res.data.start_url,
      })
      if (!whName.trim() && res.data.bot_name) {
        setWhName(`${res.data.bot_name} (@${res.data.bot_username})`)
      }
      setMsg(res.data.message)
    } else {
      setErr(res.error || '初始化 Bot 失败')
    }
  }

  const handleDiscoverChats = async () => {
    setMsg('')
    setErr('')
    if (!whToken.trim()) {
      setErr('请先填入 @BotFather 生成的 HTTP API Token')
      return
    }
    setDiscovering(true)
    const res = await apiRequest<DiscoverTelegramChatsResult>(`${apiBase}/telegram/chats`, {
      method: 'POST',
      body: JSON.stringify({ bot_token: whToken }),
    })
    setDiscovering(false)
    if (res.ok && res.data) {
      setBotInfo({
        username: res.data.bot_username,
        name: res.data.bot_name,
        startUrl: res.data.start_url || `https://t.me/${res.data.bot_username}?start=wordrec`,
      })
      setDiscoveredChats(res.data.chats)
      if (!whName.trim() && res.data.bot_name) {
        setWhName(`${res.data.bot_name} (@${res.data.bot_username})`)
      }
      if (res.data.chats.length === 1 && !whChatId.trim()) {
        setWhChatId(res.data.chats[0].chat_id)
        setMsg(`已验证 @${res.data.bot_username} 并自动填入 Chat ID：${res.data.chats[0].chat_id}`)
      } else if (res.data.chats.length > 0) {
        setMsg(`已验证 @${res.data.bot_username}，请从下方选择要接收通知的会话`)
      } else {
        setMsg(`已验证 @${res.data.bot_username}，但暂未收到消息。请先在 Telegram 给 @${res.data.bot_username} 发送 /start 或将其拉入群组，再重新点击获取`)
      }
    } else {
      setBotInfo(null)
      setDiscoveredChats(null)
      setErr(res.error || '验证 Bot Token 失败')
    }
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
      setMsg(`已添加「${res.data.name}」，可点击下方「测试」验证连通性`)
      setWhName('')
      setWhUrl('')
      setWhToken('')
      setWhChatId('')
      setBotInfo(null)
      setDiscoveredChats(null)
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
        <h3 style={{ margin: '0 0 6px', fontSize: 16 }}>配置 Telegram Bot（@BotFather）/ Webhook</h3>
        <p style={{ margin: '0 0 14px', fontSize: 13, color: 'var(--text-muted)' }}>
          {description || '支持使用 Telegram @BotFather 创建的机器人接收任务通知，或接入通用 HTTP Webhook。'}
        </p>

        <form onSubmit={handleCreate}>
          <div className="grid-2" style={{ marginBottom: 12 }}>
            <div className="field" style={{ marginBottom: 0 }}>
              <label>通道类型</label>
              <select
                className="select"
                value={whChannel}
                onChange={(e) => setWhChannel(e.target.value as 'telegram' | 'generic')}
              >
                <option value="telegram">Telegram Bot（@BotFather）</option>
                <option value="generic">通用 Webhook (POST JSON)</option>
              </select>
            </div>
            <div className="field" style={{ marginBottom: 0 }}>
              <label>备注名称</label>
              <input
                className="input"
                value={whName}
                onChange={(e) => setWhName(e.target.value)}
                placeholder="例如：我的 Telegram 通知 Bot（获取后可自动填）"
                required
              />
            </div>
          </div>

          {whChannel === 'telegram' ? (
            <>
              <div
                style={{
                  marginBottom: 12,
                  padding: '10px 12px',
                  borderRadius: 10,
                  border: '1px solid var(--border)',
                  background: 'var(--surface-subtle)',
                  fontSize: 12.5,
                  color: 'var(--text-secondary)',
                  lineHeight: 1.6,
                }}
              >
                <strong>@BotFather 3 步接入：</strong>
                1) Telegram 搜索 <code className="mono">@BotFather</code> 发送 <code className="mono">/newbot</code>，复制拿到的 <strong>HTTP API Token</strong>；
                2) 给你的 Bot 发一条 <code className="mono">/start</code>（或拉进群组发任意消息）；
                3) 粘贴 Token 后点击「<strong>验证并获取 Chat ID</strong>」，一键填入保存并测试。
              </div>

              <div className="field" style={{ marginBottom: 12 }}>
                <label>BotFather HTTP API Token</label>
                <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                  <input
                    className="input mono"
                    type="password"
                    style={{ flex: 1, minWidth: 240 }}
                    value={whToken}
                    onChange={(e) => setWhToken(e.target.value)}
                    placeholder="123456789:AAHxxxxxxxxxxxxxxxxxxxxxxxxx"
                    required
                  />
                  <button
                    type="button"
                    className="btn btn-primary"
                    disabled={initializing || !whToken.trim()}
                    onClick={() => void handleInitBot()}
                    title="为刚在 @BotFather 创建的新机器人自动写入简介、命令菜单并清理旧 Webhook"
                  >
                    <Sparkles size={14} />
                    {initializing ? '初始化中...' : '一键初始化 Bot'}
                  </button>
                  <button
                    type="button"
                    className="btn btn-outline"
                    disabled={discovering || !whToken.trim()}
                    onClick={() => void handleDiscoverChats()}
                  >
                    <Search size={14} />
                    {discovering ? '验证中...' : '验证并获取 Chat ID'}
                  </button>
                </div>
                {botInfo && (
                  <div style={{ marginTop: 8, fontSize: 12.5, color: 'var(--success)', display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}>
                      <CheckCircle2 size={13} />
                      已验证 Bot：{botInfo.name}（@{botInfo.username}）
                    </span>
                    {botInfo.startUrl && (
                      <a
                        href={botInfo.startUrl}
                        target="_blank"
                        rel="noreferrer"
                        className="btn btn-outline btn-sm"
                        style={{ padding: '2px 8px', fontSize: 12 }}
                      >
                        <ExternalLink size={12} />
                        打开 @{botInfo.username} 发送 /start
                      </a>
                    )}
                  </div>
                )}
              </div>

              {discoveredChats && discoveredChats.length > 0 && (
                <div className="field" style={{ marginBottom: 12 }}>
                  <label>检测到的最近会话（点击自动填入 Chat ID）</label>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
                    {discoveredChats.map((ch) => {
                      const active = whChatId === ch.chat_id
                      return (
                        <button
                          key={ch.chat_id}
                          type="button"
                          className={`btn btn-sm ${active ? 'btn-primary' : 'btn-outline'}`}
                          onClick={() => setWhChatId(ch.chat_id)}
                        >
                          {ch.title} · {chatTypeLabel(ch.type)} ({ch.chat_id})
                        </button>
                      )
                    })}
                  </div>
                </div>
              )}

              <div className="field" style={{ marginBottom: 12 }}>
                <label>目标 Chat ID（私聊为正整数，群组/频道通常以 - 或 -100 开头）</label>
                <input
                  className="input mono"
                  value={whChatId}
                  onChange={(e) => setWhChatId(e.target.value)}
                  placeholder="例如：123456789 或 -1001234567890"
                  required
                />
              </div>
            </>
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
