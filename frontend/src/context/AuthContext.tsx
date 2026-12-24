import React, { createContext, useContext, useEffect, useState } from 'react'
import { apiRequest, getRefreshToken, getToken, setRefreshToken, setToken, shouldProactivelyRefresh, User } from '../api/client'

interface AuthContextValue {
  user: User | null
  loading: boolean
  login: (username: string, password: string) => Promise<{ ok: boolean; user?: User; error?: string }>
  register: (payload: {
    username: string
    name: string
    password: string
    invite_code: string
  }) => Promise<{ ok: boolean; user?: User; error?: string }>
  logout: () => void
  refreshMe: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)

  const refreshMe = async () => {
    const token = getToken()
    const rt = getRefreshToken()
    if (!token && !rt) {
      setUser(null)
      setLoading(false)
      return
    }
    // Proactively rotate tokens on app load only if at least 8h have passed since last refresh token rotation.
    if (rt && shouldProactivelyRefresh()) {
      const rRes = await apiRequest<{ token: string; refresh_token?: string; user: User }>(
        '/api/auth/refresh',
        {
          method: 'POST',
          body: JSON.stringify({ refresh_token: rt }),
        },
        false,
      )
      if (rRes.ok && rRes.data?.token) {
        setToken(rRes.data.token)
        if (rRes.data.refresh_token) {
          setRefreshToken(rRes.data.refresh_token, rRes.data.refresh_token !== rt)
        }
        setUser(rRes.data.user)
        setLoading(false)
        return
      }
      setToken('')
      setRefreshToken('')
      setUser(null)
      setLoading(false)
      return
    }
    const res = await apiRequest<User>('/api/auth/me')
    if (res.ok && res.data) {
      setUser(res.data)
    } else {
      setToken('')
      setRefreshToken('')
      setUser(null)
    }
    setLoading(false)
  }

  useEffect(() => {
    void refreshMe()
  }, [])

  const login = async (username: string, password: string) => {
    const res = await apiRequest<{ token: string; refresh_token?: string; user: User }>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    })
    if (res.ok && res.data) {
      setToken(res.data.token)
      if (res.data.refresh_token) setRefreshToken(res.data.refresh_token)
      setUser(res.data.user)
      return { ok: true, user: res.data.user }
    }
    return { ok: false, error: res.error || '登录失败' }
  }

  const register = async (payload: {
    username: string
    name: string
    password: string
    invite_code: string
  }) => {
    const res = await apiRequest<{ token: string; refresh_token?: string; user: User }>('/api/auth/register', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    if (res.ok && res.data) {
      setToken(res.data.token)
      if (res.data.refresh_token) setRefreshToken(res.data.refresh_token)
      setUser(res.data.user)
      return { ok: true, user: res.data.user }
    }
    return { ok: false, error: res.error || '注册失败' }
  }

  const logout = () => {
    if (getToken()) {
      void apiRequest('/api/auth/logout', { method: 'POST' }, false)
    }
    setToken('')
    setRefreshToken('')
    setUser(null)
  }

  return (
    <AuthContext.Provider value={{ user, loading, login, register, logout, refreshMe }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used inside AuthProvider')
  return ctx
}
