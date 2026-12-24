import { AlertCircle, ArrowRight, CheckCircle2, LogOut, RotateCcw, Volume2, X } from 'lucide-react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { apiRequest, MemoryStage, SessionWord } from '../api/client'

interface SingleAnswerResult {
  record_id: number
  cc: number
  ic: number
  memory_stage: MemoryStage
  retention: number
  interval_days: number
  next_review_at: string
}

interface SessionMistakeEntry {
  word: SessionWord
  wrongCount: number
  recovered: boolean
}

interface QueueItem {
  word: SessionWord
  isRecheck: boolean
}

const UNKNOWN_CHOICE = '__UNKNOWN__'

function stageMeta(stage: MemoryStage) {
  switch (stage) {
    case 'learning':
      return { label: '学习中', cls: 'badge-red' }
    case 'reviewing':
      return { label: '巩固中', cls: 'badge-blue' }
    case 'mastered':
      return { label: '已掌握', cls: 'badge-green' }
    default:
      return { label: '新词', cls: 'badge-gray' }
  }
}

function formatInterval(days: number) {
  if (!days || days <= 0) return '稍后复习'
  if (days < 1 / 24) {
    return `${Math.max(1, Math.round(days * 1440))} 分钟后复习`
  }
  if (days < 1) {
    return `${Math.max(1, Math.round(days * 24))} 小时后复习`
  }
  return `${Math.round(days * 10) / 10} 天后复习`
}

export function StudyPage() {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const modeParam = searchParams.get('mode') || 'smart'
  const [rangeLabel, setRangeLabel] = useState('')
  const [queue, setQueue] = useState<QueueItem[]>([])
  const [idx, setIdx] = useState(0)
  const [selectedWrong, setSelectedWrong] = useState<string | null>(null)
  const [answeredCorrect, setAnsweredCorrect] = useState(false)
  const advanceTimerRef = useRef<number | null>(null)
  const [lastFeedback, setLastFeedback] = useState<string>('')
  const [recordId, setRecordId] = useState(0)
  const [correctCount, setCorrectCount] = useState(0)
  const [wrongCount, setWrongCount] = useState(0)
  const [saving, setSaving] = useState(false)
  const [exhausted, setExhausted] = useState(false)
  const [isRecheckRound, setIsRecheckRound] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [sessionMistakes, setSessionMistakes] = useState<Record<number, SessionMistakeEntry>>({})
  const [showMistakeDrawer, setShowMistakeDrawer] = useState(false)
  const [wordsSinceCheck, setWordsSinceCheck] = useState(0)
  const [checkpointBanner, setCheckpointBanner] = useState('')
  const [accent, setAccent] = useState<'us' | 'uk'>(() => {
    try {
      return localStorage.getItem('wordrec_accent') === 'uk' ? 'uk' : 'us'
    } catch {
      return 'us'
    }
  })
  const CHECKPOINT_EVERY = 5

  const answeredCount = correctCount + wrongCount
  const mistakeList = Object.values(sessionMistakes)
  const unrecoveredMistakes = mistakeList.filter((m) => !m.recovered)
  const recoveredCount = mistakeList.filter((m) => m.recovered).length

  const fetchBatch = useCallback(async (targetMode: string, resetStats: boolean) => {
    if (resetStats) {
      setLoading(true)
      setRecordId(0)
      setCorrectCount(0)
      setWrongCount(0)
      setExhausted(false)
      setIsRecheckRound(false)
      setSessionMistakes({})
      setShowMistakeDrawer(false)
      setWordsSinceCheck(0)
      setCheckpointBanner('')
    }
    setError('')
    if (advanceTimerRef.current !== null) {
      window.clearTimeout(advanceTimerRef.current)
      advanceTimerRef.current = null
    }
    setSelectedWrong(null)
    setAnsweredCorrect(false)
    setLastFeedback('')
    const batchSize = targetMode === 'all' || targetMode === 'smart' ? 20 : 50
    const res = await apiRequest<{ range: string; words: SessionWord[] }>(
      `/api/study/session?mode=${encodeURIComponent(targetMode)}&limit=${batchSize}`,
    )
    if (res.ok && res.data) {
      setRangeLabel(res.data.range)
      setQueue(res.data.words.map((w) => ({ word: w, isRecheck: false })))
      setIdx(0)
    } else {
      setError(res.error || '无法加载练习词单')
    }
    setLoading(false)
  }, [])

  useEffect(() => {
    void fetchBatch(modeParam, true)
  }, [fetchBatch, modeParam])

  const currentItem = queue[idx]
  const current = currentItem?.word

  const startRecheckRound = useCallback(
    (onlyUnrecovered = false) => {
      const target = onlyUnrecovered ? unrecoveredMistakes : mistakeList
      if (!target.length) return
      setShowMistakeDrawer(false)
      setExhausted(false)
      setSelectedWrong(null)
      setLastFeedback('')
      setCheckpointBanner('')
      setWordsSinceCheck(0)
      setIsRecheckRound(true)
      setQueue(target.map((m) => ({ word: m.word, isRecheck: true })))
      setIdx(0)
    },
    [mistakeList, unrecoveredMistakes],
  )

  const nextWord = useCallback(async () => {
    if (advanceTimerRef.current !== null) {
      window.clearTimeout(advanceTimerRef.current)
      advanceTimerRef.current = null
    }
    setSelectedWrong(null)
    setAnsweredCorrect(false)
    setLastFeedback('')

    // Every CHECKPOINT_EVERY non-recheck words, force a quick mistake-consolidation checkpoint if unrecovered mistakes exist.
    const nextSince = currentItem?.isRecheck ? 0 : wordsSinceCheck + 1
    if (!isRecheckRound && !currentItem?.isRecheck && nextSince >= CHECKPOINT_EVERY && unrecoveredMistakes.length > 0) {
      const toReview = unrecoveredMistakes.map((m) => m.word)
      setWordsSinceCheck(0)
      setCheckpointBanner(`阶段错题巩固：已连背 ${CHECKPOINT_EVERY} 词，先把这 ${toReview.length} 个错词再背一遍再继续！`)
      setQueue((prev) => {
        const before = prev.slice(0, idx + 1)
        const after = prev.slice(idx + 1).filter((q) => !toReview.some((r) => r.id === q.word.id))
        return [...before, ...toReview.map((w) => ({ word: w, isRecheck: true })), ...after]
      })
      setIdx(idx + 1)
      return
    }

    if (currentItem?.isRecheck) {
      setWordsSinceCheck(0)
    } else {
      setWordsSinceCheck(nextSince)
      setCheckpointBanner('')
    }

    if (idx + 1 < queue.length) {
      setIdx(idx + 1)
      return
    }
    if (!isRecheckRound && (modeParam === 'all' || modeParam === 'smart') && unrecoveredMistakes.length === 0) {
      await fetchBatch(modeParam, false)
      return
    }
    setExhausted(true)
  }, [currentItem?.isRecheck, fetchBatch, idx, isRecheckRound, modeParam, queue.length, unrecoveredMistakes, wordsSinceCheck])

  const chooseOption = useCallback(
    async (opt: string) => {
      if (!current || selectedWrong !== null || answeredCorrect || saving) return
      const isUnknown = opt === UNKNOWN_CHOICE
      const correct = !isUnknown && opt === current.trans
      setSaving(true)

      if (correct) {
        setAnsweredCorrect(true)
      } else {
        setSelectedWrong(opt)
      }

      const res = await apiRequest<SingleAnswerResult>('/api/study/answer', {
        method: 'POST',
        body: JSON.stringify({
          record_id: recordId,
          range: isRecheckRound ? `${rangeLabel || '练习'} · 错题复查` : rangeLabel || '智能遗忘曲线复习',
          wid: current.id,
          correct,
        }),
      })
      setSaving(false)

      if (res.ok && res.data) {
        setRecordId(res.data.record_id)
        setCorrectCount(res.data.cc)
        setWrongCount(res.data.ic)
      } else {
        setError(res.error || '保存答题进度失败')
        if (correct) {
          setAnsweredCorrect(false)
          return
        }
      }

      if (correct) {
        // If this word was previously missed in this session, mark it as recovered!
        setSessionMistakes((prev) => {
          if (!prev[current.id]) return prev
          return {
            ...prev,
            [current.id]: { ...prev[current.id], recovered: true },
          }
        })
        advanceTimerRef.current = window.setTimeout(() => {
          advanceTimerRef.current = null
          void nextWord()
        }, 700)
      } else {
        const scheduleTip = res.ok && res.data ? formatInterval(res.data.interval_days) : '稍后复查'
        setLastFeedback(
          isUnknown
            ? `已标记不认识，记入错题本（${scheduleTip}），稍后将在本轮复查`
            : `答错了，已记入错题本（${scheduleTip}），稍后将在本轮复查`,
        )

        setSessionMistakes((prev) => {
          const existing = prev[current.id]
          return {
            ...prev,
            [current.id]: {
              word: current,
              wrongCount: existing ? existing.wrongCount + 1 : 1,
              recovered: false,
            },
          }
        })

        // Queue this missed word 2-3 cards later for in-session re-check (avoid duplicate pending recheck right after).
        setQueue((prev) => {
          const alreadyPending = prev.slice(idx + 1).some((q) => q.word.id === current.id)
          if (alreadyPending) return prev
          const copy = [...prev]
          const insertPos = Math.min(idx + 3, copy.length)
          copy.splice(insertPos, 0, { word: current, isRecheck: true })
          return copy
        })
      }
    },
    [current, idx, isRecheckRound, nextWord, rangeLabel, recordId, saving, selectedWrong],
  )

  const toggleAccent = useCallback(() => {
    setAccent((prev) => {
      const next = prev === 'us' ? 'uk' : 'us'
      try {
        localStorage.setItem('wordrec_accent', next)
      } catch {
        // Ignore storage errors.
      }
      return next
    })
  }, [])

  const speakWithBrowserTTS = useCallback(
    (text: string) => {
      if (typeof window === 'undefined' || !('speechSynthesis' in window) || !text) return
      try {
        window.speechSynthesis.cancel()
        const utter = new SpeechSynthesisUtterance(text)
        const targetLang = accent === 'uk' ? 'en-GB' : 'en-US'
        utter.lang = targetLang
        utter.rate = 0.94
        const voices = window.speechSynthesis.getVoices()
        const candidates = voices.filter((v) => v.lang.toLowerCase().startsWith(targetLang.toLowerCase().slice(0, 2)))
        const preferred =
          candidates.find((v) => /natural|neural|online|aria|jenny|samantha|google/i.test(v.name) && v.lang.toLowerCase() === targetLang.toLowerCase()) ||
          candidates.find((v) => v.lang.toLowerCase() === targetLang.toLowerCase()) ||
          candidates[0]
        if (preferred) utter.voice = preferred
        window.speechSynthesis.speak(utter)
      } catch {
        // Ignore speech synthesis errors on restricted browsers.
      }
    },
    [accent],
  )

  // Client-side only audio playback (zero backend traffic):
  // 1) Try real-human dictionary audio directly from browser; 2) fallback to best available browser TTS voice.
  const speakWord = useCallback(
    (text: string) => {
      const clean = text.trim()
      if (!clean) return
      try {
        const typeParam = accent === 'uk' ? 1 : 2
        const audio = new Audio(`https://dict.youdao.com/dictvoice?audio=${encodeURIComponent(clean)}&type=${typeParam}`)
        let fellBack = false
        const fallback = () => {
          if (fellBack) return
          fellBack = true
          speakWithBrowserTTS(clean)
        }
        audio.onerror = fallback
        const p = audio.play()
        if (p && typeof p.catch === 'function') {
          p.catch(fallback)
        }
      } catch {
        speakWithBrowserTTS(clean)
      }
    },
    [accent, speakWithBrowserTTS],
  )

  // Keyboard shortcuts: 1-4 to pick option, E/5 for "我不认识", S to pronounce, Enter/Space to continue after wrong answer
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (exhausted || loading || !current || showMistakeDrawer) return
      if (e.key === 's' || e.key === 'S') {
        e.preventDefault()
        speakWord(current.word)
        return
      }
      if (selectedWrong === null && !answeredCorrect && ['1', '2', '3', '4'].includes(e.key)) {
        const optionIdx = Number(e.key) - 1
        if (current.options[optionIdx]) {
          e.preventDefault()
          void chooseOption(current.options[optionIdx])
        }
      } else if (selectedWrong === null && !answeredCorrect && (e.key === 'e' || e.key === 'E' || e.key === '5')) {
        e.preventDefault()
        void chooseOption(UNKNOWN_CHOICE)
      } else if (selectedWrong !== null && (e.key === 'Enter' || e.key === ' ')) {
        e.preventDefault()
        void nextWord()
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [answeredCorrect, chooseOption, current, exhausted, loading, nextWord, selectedWrong, showMistakeDrawer, speakWord])

  useEffect(() => {
    return () => {
      if (advanceTimerRef.current !== null) {
        window.clearTimeout(advanceTimerRef.current)
      }
    }
  }, [])

  const changeMode = (m: string) => {
    setSearchParams({ mode: m })
  }

  const handleExit = () => {
    if (!exhausted && mistakeList.length > 0 && answeredCount > 0) {
      setExhausted(true)
      return
    }
    navigate('/')
  }

  const meta = current ? stageMeta(current.memory_stage) : null

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">背单词</h1>
          <p className="page-subtitle">智能遗忘曲线调度复习 · 答错自动在本轮加入错题复查</p>
        </div>
        <div className="toolbar" style={{ marginBottom: 0 }}>
          {mistakeList.length > 0 && !exhausted && (
            <button
              className="btn btn-outline"
              style={{ color: 'var(--danger)', borderColor: 'rgba(220, 38, 38, 0.35)' }}
              onClick={() => setShowMistakeDrawer(true)}
            >
              <AlertCircle size={15} />
              本轮错题 {mistakeList.length}
            </button>
          )}
          <select
            className="select"
            style={{ width: 'auto' }}
            value={modeParam}
            onChange={(e) => changeMode(e.target.value)}
          >
            <option value="smart">智能遗忘曲线复习</option>
            <option value="spotcheck">抽查已背会单词</option>
            <option value="all">随机词库练习</option>
            <option value="assigned">老师分配词汇</option>
            <option value="mistakes">错题本复习</option>
            {modeParam.startsWith('assignment:') && <option value={modeParam}>当前指定任务</option>}
          </select>
          <button className="btn btn-outline" onClick={handleExit}>
            <LogOut size={15} />
            {!exhausted && mistakeList.length > 0 ? '结束并复查' : '结束并返回'}
          </button>
        </div>
      </div>

      {error && <div className="alert alert-error">{error}</div>}

      {showMistakeDrawer && (
        <div className="card" style={{ marginBottom: 18 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 12 }}>
            <h3 style={{ margin: 0, fontSize: 16, display: 'flex', alignItems: 'center', gap: 8 }}>
              <AlertCircle size={17} color="var(--danger)" />
              本轮错题复查清单（{mistakeList.length} 词）
            </h3>
            <div style={{ display: 'flex', gap: 8 }}>
              <button className="btn btn-primary btn-sm" onClick={() => startRecheckRound(false)}>
                立即复查全部错题
              </button>
              <button className="btn btn-outline btn-sm" onClick={() => setShowMistakeDrawer(false)}>
                <X size={14} />
                收起
              </button>
            </div>
          </div>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>单词</th>
                  <th>释义</th>
                  <th>本轮错误</th>
                  <th>复查状态</th>
                </tr>
              </thead>
              <tbody>
                {mistakeList.map((m) => (
                  <tr key={m.word.id}>
                    <td style={{ fontWeight: 600 }}>{m.word.word}</td>
                    <td>{m.word.trans}</td>
                    <td>
                      <span className="badge badge-red">{m.wrongCount} 次</span>
                    </td>
                    <td>
                      {m.recovered ? (
                        <span className="badge badge-green">复查通过</span>
                      ) : (
                        <span className="badge badge-gray">待复查</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {loading ? (
        <div className="card empty-state">正在根据遗忘曲线准备单词...</div>
      ) : exhausted ? (
        <div className="study-card" style={{ textAlign: 'center', maxWidth: 680 }}>
          <CheckCircle2 size={52} color="var(--success)" />
          <h2 style={{ margin: '14px 0 6px' }}>
            {isRecheckRound ? '本轮错题复查完成' : '当前范围已过完一遍'}
          </h2>
          <p style={{ color: 'var(--text-muted)', marginBottom: 18 }}>
            本次共作答 {answeredCount} 次 · 答对 {correctCount} · 答错 {wrongCount}
            {mistakeList.length > 0 ? ` · 本轮错题已复查通过 ${recoveredCount}/${mistakeList.length}` : ''}
          </p>

          {mistakeList.length > 0 && (
            <div style={{ textAlign: 'left', marginBottom: 22 }}>
              <div style={{ fontSize: 14, fontWeight: 700, marginBottom: 10 }}>
                本轮错题复查回顾（{mistakeList.length} 词）
              </div>
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>单词</th>
                      <th>词性</th>
                      <th>释义</th>
                      <th>错次</th>
                      <th>状态</th>
                    </tr>
                  </thead>
                  <tbody>
                    {mistakeList.map((m) => (
                      <tr key={m.word.id}>
                        <td style={{ fontWeight: 600 }}>{m.word.word}</td>
                        <td>{m.word.pos ? <span className="badge badge-blue">{m.word.pos}</span> : '-'}</td>
                        <td>{m.word.trans}</td>
                        <td>
                          <span className="badge badge-red">{m.wrongCount} 次</span>
                        </td>
                        <td>
                          {m.recovered ? (
                            <span className="badge badge-green">已复查通过</span>
                          ) : (
                            <span className="badge badge-red">建议再练</span>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          <div style={{ display: 'flex', justifyContent: 'center', gap: 10, flexWrap: 'wrap' }}>
            {mistakeList.length > 0 && (
              <button className="btn btn-primary" onClick={() => startRecheckRound(unrecoveredMistakes.length > 0)}>
                <RotateCcw size={15} />
                {unrecoveredMistakes.length > 0
                  ? `复查未通过错题 (${unrecoveredMistakes.length})`
                  : `再复查本轮错题 (${mistakeList.length})`}
              </button>
            )}
            <button
              className={mistakeList.length > 0 ? 'btn btn-outline' : 'btn btn-primary'}
              onClick={() => fetchBatch(modeParam, true)}
            >
              <RotateCcw size={15} />
              再背一组
            </button>
            <Link to="/mistakes" className="btn btn-outline">
              查看完整错题本
            </Link>
            <Link to="/" className="btn btn-outline">
              返回主页
            </Link>
          </div>
        </div>
      ) : !current ? (
        <div className="card empty-state">
          <p>当前模式下暂无可练习的单词。</p>
          <button className="btn btn-primary" onClick={() => changeMode('smart')}>
            切换到智能遗忘曲线复习
          </button>
        </div>
      ) : (
        <div className="study-card">
          <div
            style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              gap: 8,
              flexWrap: 'wrap',
              fontSize: 13,
              color: 'var(--text-muted)',
              marginBottom: 8,
            }}
          >
            <span>
              已答 <strong>{answeredCount}</strong> 次 · 进度 <strong>{Math.min(idx + 1, queue.length)}</strong>/{queue.length}
              {!isRecheckRound && !currentItem.isRecheck && unrecoveredMistakes.length > 0 && (
                <span style={{ marginLeft: 8, color: 'var(--warning)', fontWeight: 600 }}>
                  · 距错题巩固 {Math.max(1, CHECKPOINT_EVERY - wordsSinceCheck)} 词
                </span>
              )}
            </span>
            <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
              {currentItem.isRecheck && <span className="badge badge-red">本轮错题复查</span>}
              {!currentItem.isRecheck && current.is_spot_check && (
                <span className="badge badge-green">抽查巩固</span>
              )}
              {meta && (
                <span className={`badge ${meta.cls}`}>
                  {meta.label}
                  {current.memory_stage !== 'new' ? ` · 保持率 ${current.retention}%` : ''}
                </span>
              )}
            </div>
          </div>

          {checkpointBanner && currentItem.isRecheck && (
            <div
              style={{
                marginBottom: 10,
                padding: '8px 12px',
                borderRadius: 10,
                background: 'var(--warning-soft)',
                color: 'var(--warning)',
                fontSize: 12.5,
                fontWeight: 600,
                textAlign: 'center',
              }}
            >
              {checkpointBanner}
            </div>
          )}

          <div className="study-word" style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 10 }}>
            <span>{current.word}</span>
            <button
              type="button"
              className="btn btn-outline btn-sm"
              onClick={() => speakWord(current.word)}
              title="朗读单词（快捷键 S，优先真人发音）"
              style={{ borderRadius: 999, padding: '6px 8px' }}
            >
              <Volume2 size={16} />
            </button>
            <button
              type="button"
              className="btn btn-outline btn-sm"
              onClick={toggleAccent}
              title="切换美音 / 英音"
              style={{ borderRadius: 999, padding: '4px 9px', fontSize: 11.5 }}
            >
              {accent === 'uk' ? '英' : '美'}
            </button>
          </div>
          <div style={{ textAlign: 'center', color: 'var(--text-muted)', fontSize: 13 }}>
            {current.pos ? <span className="badge badge-blue">{current.pos}</span> : '请选择正确释义'}
          </div>

          <div className="option-grid">
            {current.options.map((opt, i) => {
              let cls = 'option-btn'
              if (answeredCorrect && opt === current.trans) {
                cls += ' correct'
              } else if (selectedWrong !== null) {
                if (opt === current.trans) cls += ' correct'
                else if (opt === selectedWrong) cls += ' wrong'
              }
              return (
                <button
                  key={opt}
                  className={cls}
                  disabled={selectedWrong !== null || answeredCorrect || saving}
                  onClick={() => void chooseOption(opt)}
                >
                  <span className="option-key">{i + 1}</span>
                  <span>{opt}</span>
                </button>
              )
            })}
          </div>

          <button
            className={`option-btn${selectedWrong === UNKNOWN_CHOICE ? ' wrong' : ''}`}
            style={{ width: '100%', marginTop: 10, justifyContent: 'center', borderStyle: 'dashed' }}
            disabled={selectedWrong !== null || answeredCorrect || saving}
            onClick={() => void chooseOption(UNKNOWN_CHOICE)}
          >
            <span className="option-key">E</span>
            <span>我不认识（直接查看释义，不瞎猜）</span>
          </button>

          {selectedWrong !== null && (
            <div
              style={{
                marginTop: 22,
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                gap: 10,
                flexWrap: 'wrap',
              }}
            >
              <span style={{ fontSize: 13.5, fontWeight: 600, color: 'var(--danger)' }}>
                {lastFeedback || '答错了，已记入错题本'}
              </span>
              <button className="btn btn-primary" onClick={() => void nextWord()}>
                下一词
                <ArrowRight size={15} />
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
