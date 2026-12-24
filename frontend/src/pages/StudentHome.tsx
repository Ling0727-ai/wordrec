import { AlertCircle, BookMarked, Brain, GraduationCap, Play, Search } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { apiRequest, ForgettingCurveSummary, StudentOverview } from '../api/client'
import { useAuth } from '../context/AuthContext'

function ForgettingCurveChart({ points }: { points: ForgettingCurveSummary['curve_points'] }) {
  if (!points.length) {
    return <div className="empty-state">完成几次练习后，这里将生成你的专属遗忘曲线</div>
  }

  const width = 560
  const height = 160
  const padX = 36
  const padTop = 18
  const padBottom = 30
  const innerW = width - padX * 2
  const innerH = height - padTop - padBottom

  const stepX = points.length > 1 ? innerW / (points.length - 1) : innerW
  const maxDue = Math.max(...points.map((p) => p.due_count), 1)

  const coords = points.map((p, i) => {
    const x = padX + i * stepX
    const y = padTop + innerH - (Math.min(100, Math.max(0, p.avg_retention)) / 100) * innerH
    return { x, y, p }
  })

  const linePath = coords.map((c, i) => `${i === 0 ? 'M' : 'L'} ${c.x} ${c.y}`).join(' ')
  const areaPath = `${linePath} L ${coords[coords.length - 1].x} ${padTop + innerH} L ${coords[0].x} ${padTop + innerH} Z`

  return (
    <svg
      viewBox={`0 0 ${width} ${height}`}
      style={{ width: '100%', height: 'auto', display: 'block' }}
      role="img"
      aria-label="未来7天记忆保持率与待复习预测"
    >
      <defs>
        <linearGradient id="retentionFill" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor="#2563eb" stopOpacity="0.28" />
          <stop offset="100%" stopColor="#2563eb" stopOpacity="0.02" />
        </linearGradient>
      </defs>

      {[0, 50, 100].map((v) => {
        const y = padTop + innerH - (v / 100) * innerH
        return (
          <g key={v}>
            <line
              x1={padX}
              y1={y}
              x2={width - padX}
              y2={y}
              stroke="rgba(15, 23, 42, 0.08)"
              strokeDasharray={v === 0 ? undefined : '4 4'}
            />
            <text x={padX - 8} y={y + 4} textAnchor="end" fontSize="10" fill="#64748b">
              {v}%
            </text>
          </g>
        )
      })}

      {/* Due count bars */}
      {coords.map(({ x, p }) => {
        if (p.due_count <= 0) return null
        const barH = Math.max(6, (p.due_count / maxDue) * (innerH * 0.55))
        return (
          <rect
            key={`bar-${p.day_offset}`}
            x={x - 10}
            y={padTop + innerH - barH}
            width={20}
            height={barH}
            rx={5}
            fill="rgba(217, 119, 6, 0.24)"
          />
        )
      })}

      <path d={areaPath} fill="url(#retentionFill)" />
      <path d={linePath} fill="none" stroke="#2563eb" strokeWidth={2.5} strokeLinecap="round" strokeLinejoin="round" />

      {coords.map(({ x, y, p }) => (
        <g key={`pt-${p.day_offset}`}>
          <circle cx={x} cy={y} r={4} fill="#fff" stroke="#2563eb" strokeWidth={2.2} />
          <text x={x} y={y - 9} textAnchor="middle" fontSize="10" fontWeight="600" fill="#1e3a8a">
            {p.avg_retention}%
          </text>
          <text x={x} y={height - 10} textAnchor="middle" fontSize="10.5" fill="#475569">
            {p.label}
          </text>
        </g>
      ))}
    </svg>
  )
}

export function StudentHome() {
  const { user } = useAuth()
  const navigate = useNavigate()
  const [data, setData] = useState<StudentOverview | null>(null)
  const [curve, setCurve] = useState<ForgettingCurveSummary | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    Promise.all([
      apiRequest<StudentOverview>('/api/study/overview'),
      apiRequest<ForgettingCurveSummary>('/api/study/forgetting-curve'),
    ]).then(([ovRes, fcRes]) => {
      if (ovRes.ok && ovRes.data) setData(ovRes.data)
      if (fcRes.ok && fcRes.data) setCurve(fcRes.data)
      setLoading(false)
    })
  }, [])

  const accuracy =
    data && data.total_correct + data.total_wrong > 0
      ? Math.round((data.total_correct / (data.total_correct + data.total_wrong)) * 100)
      : 0

  const dueCount = curve?.due_count ?? data?.due_count ?? 0
  const hasStudied =
    curve && curve.learning_count + curve.reviewing_count + curve.mastered_count > 0

  return (
    <div>
      <section className="hero-banner">
        <div>
          <h1 className="hero-banner-title">你好，{user?.name}</h1>
          <p className="hero-banner-sub">
            {dueCount > 0
              ? `根据遗忘曲线，当前有 ${dueCount} 个单词到达最佳复习窗口，建议立即进行智能复习。`
              : data?.mistake_count
                ? `当前有 ${data.mistake_count} 个错词待巩固，建议优先完成老师任务或错题复习。`
                : '保持每天一小步，随时开始今日智能单词练习。'}
            {' '}今日已背 <strong>{data?.today_studied ?? 0}</strong> 词
            {(data?.streak_days ?? 0) > 0 ? ` · 已连续打卡 ${data?.streak_days} 天` : ''}
          </p>
        </div>
        <button className="hero-cta" onClick={() => navigate('/study?mode=smart')}>
          <Brain size={16} />
          {dueCount > 0 ? `智能复习 (${dueCount})` : '开始智能背单词'}
        </button>
      </section>

      <div className="grid-3" style={{ marginBottom: 22 }}>
        <div className="action-card" onClick={() => navigate('/study?mode=smart')}>
          <span className="action-icon" style={{ background: 'var(--primary-soft)', color: 'var(--primary)' }}>
            <GraduationCap size={23} />
          </span>
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: 17, fontWeight: 700 }}>智能背单词</div>
            <div style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 3 }}>
              遗忘曲线优先调度 + 本轮错题复查
            </div>
          </div>
          <div className="action-card-arrow" style={{ fontSize: 13, fontWeight: 600, color: 'var(--primary)' }}>
            {dueCount > 0 ? `${dueCount} 词待复习 →` : '开始练习 →'}
          </div>
        </div>

        <div className="action-card" onClick={() => navigate('/mistakes')}>
          <span className="action-icon" style={{ background: 'var(--danger-soft)', color: 'var(--danger)' }}>
            <AlertCircle size={23} />
          </span>
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: 17, fontWeight: 700 }}>错题本</div>
            <div style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 3 }}>
              共 {data?.mistake_count ?? 0} 个错词等待巩固
            </div>
          </div>
          <div className="action-card-arrow" style={{ fontSize: 13, fontWeight: 600, color: 'var(--danger)' }}>
            查看错题 →
          </div>
        </div>

        <div className="action-card" onClick={() => navigate('/words')}>
          <span className="action-icon" style={{ background: 'var(--success-soft)', color: 'var(--success)' }}>
            <Search size={23} />
          </span>
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: 17, fontWeight: 700 }}>所有单词</div>
            <div style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 3 }}>
              按词性、错题与分配范围筛选
            </div>
          </div>
          <div className="action-card-arrow" style={{ fontSize: 13, fontWeight: 600, color: 'var(--success)' }}>
            浏览词库 ({data?.total_words ?? 0}) →
          </div>
        </div>
      </div>

      <div className="grid-4" style={{ marginBottom: 22 }}>
        <div className="stat-card">
          <div className="stat-label">待复习（到期）</div>
          <div className="stat-value" style={{ color: dueCount > 0 ? 'var(--warning)' : 'var(--success)' }}>
            {dueCount}
          </div>
        </div>
        <div className="stat-card">
          <div className="stat-label">平均记忆保持率</div>
          <div className="stat-value" style={{ color: 'var(--primary)' }}>
            {data?.avg_retention ?? 0}%
          </div>
        </div>
        <div className="stat-card">
          <div className="stat-label">总体正确率</div>
          <div className="stat-value" style={{ color: accuracy >= 80 ? 'var(--success)' : undefined }}>
            {accuracy}%
          </div>
        </div>
        <div className="stat-card">
          <div className="stat-label">已掌握词数</div>
          <div className="stat-value" style={{ color: 'var(--success)' }}>
            {curve?.mastered_count ?? 0}
          </div>
        </div>
      </div>

      <div className="card" style={{ marginBottom: 22 }}>
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            gap: 12,
            flexWrap: 'wrap',
            marginBottom: 12,
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <Brain size={18} color="var(--primary)" />
            <h3 style={{ margin: 0, fontSize: 16 }}>智能遗忘曲线（未来 7 天预测）</h3>
          </div>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', fontSize: 12 }}>
            <span className="badge badge-gray">未学 {curve?.new_count ?? data?.total_words ?? 0}</span>
            <span className="badge badge-red">学习中 {curve?.learning_count ?? 0}</span>
            <span className="badge badge-blue">巩固中 {curve?.reviewing_count ?? 0}</span>
            <span className="badge badge-green">已掌握 {curve?.mastered_count ?? 0}</span>
          </div>
        </div>

        {loading ? (
          <div className="empty-state">加载中...</div>
        ) : !hasStudied ? (
          <div className="empty-state">还没有记忆数据，开始背第一组单词后将自动生成遗忘曲线</div>
        ) : (
          <>
            <ForgettingCurveChart points={curve?.curve_points ?? []} />
            <div
              style={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                flexWrap: 'wrap',
                gap: 8,
                marginTop: 6,
                fontSize: 12,
                color: 'var(--text-muted)',
              }}
            >
              <span>蓝线：预计平均记忆保持率（不复习情况下）· 橙柱：对应日期预计到期词数</span>
              <button className="btn btn-primary btn-sm" onClick={() => navigate('/study?mode=smart')}>
                <Play size={13} />
                按曲线复习
              </button>
            </div>
          </>
        )}
      </div>

      <div className="grid-2">
        <div className="card">
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 14 }}>
            <BookMarked size={18} color="var(--primary)" />
            <h3 style={{ margin: 0, fontSize: 16 }}>老师分配的近期任务</h3>
          </div>
          {loading ? (
            <div className="empty-state">加载中...</div>
          ) : !data?.assignments.length ? (
            <div className="empty-state">暂无老师分配的任务</div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              {data.assignments.map((a) => {
                const pct = a.completion_pct ?? 0
                const done = a.done_count ?? 0
                const status = a.status ?? 'not_started'
                return (
                  <div
                    key={a.id}
                    style={{
                      display: 'flex',
                      flexDirection: 'column',
                      gap: 8,
                      padding: '12px 14px',
                      borderRadius: 12,
                      border: '1px solid var(--border)',
                      background: 'var(--surface-hover)',
                    }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 10 }}>
                      <div style={{ minWidth: 0 }}>
                        <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
                          <span style={{ fontWeight: 600, fontSize: 14 }}>{a.title}</span>
                          {status === 'completed' ? (
                            <span className="badge badge-green">已完成</span>
                          ) : a.is_overdue ? (
                            <span className="badge badge-red">已逾期</span>
                          ) : status === 'in_progress' ? (
                            <span className="badge badge-blue">进行中</span>
                          ) : (
                            <span className="badge badge-gray">未开始</span>
                          )}
                        </div>
                        <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2 }}>
                          {a.teacher_name} · {done}/{a.word_count} 词 ({pct}%)
                          {(a.wrong_count ?? 0) > 0 ? ` · 待巩固 ${a.wrong_count} 错词` : ''}
                          {a.due_date ? ` · 截止 ${a.due_date}` : ''}
                        </div>
                      </div>
                      <button
                        className={`btn btn-sm ${status === 'completed' ? 'btn-outline' : 'btn-primary'}`}
                        onClick={() => navigate(`/study?mode=assignment:${a.id}`)}
                      >
                        <Play size={13} />
                        {status === 'completed' ? '再巩固' : status === 'in_progress' ? '继续背' : '去背诵'}
                      </button>
                    </div>
                    <div style={{ height: 5, borderRadius: 999, background: 'rgba(15, 23, 42, 0.08)', overflow: 'hidden' }}>
                      <div
                        style={{
                          height: '100%',
                          width: `${pct}%`,
                          borderRadius: 999,
                          background: status === 'completed' ? 'var(--success)' : a.is_overdue ? 'var(--danger)' : 'var(--primary)',
                          transition: 'width 0.25s ease',
                        }}
                      />
                    </div>
                  </div>
                )
              })}
            </div>
          )}
        </div>

        <div className="card">
          <h3 style={{ margin: '0 0 14px', fontSize: 16 }}>最近背诵记录</h3>
          {loading ? (
            <div className="empty-state">加载中...</div>
          ) : !data?.recent_records.length ? (
            <div className="empty-state">还没有练习记录，去背第一组单词吧</div>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>范围</th>
                    <th>对 / 错</th>
                    <th>时间</th>
                  </tr>
                </thead>
                <tbody>
                  {data.recent_records.map((r) => (
                    <tr key={r.id}>
                      <td>{r.range}</td>
                      <td>
                        <span className="badge badge-green">{r.cc} 对</span>{' '}
                        <span className="badge badge-red">{r.ic} 错</span>
                      </td>
                      <td style={{ fontSize: 12, color: 'var(--text-muted)', whiteSpace: 'nowrap' }}>
                        {new Date(r.created_at).toLocaleString()}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
