import { useState, type FormEvent } from 'react'
import { saveTokens } from '../utils/auth'
import '../css/Login.css'

type Mode = 'login' | 'register' | 'reset'

interface FormState {
  username: string
  email: string
  password: string
  confirmPassword: string
}

const initialForm: FormState = {
  username: '',
  email: '',
  password: '',
  confirmPassword: '',
}

// 后端接口约定（Go 后端 RESTful API）
const API = {
  login: '/api/v1/sessions',
  register: '/api/v1/users',
  reset: '/api/v1/users/password',
}

interface LoginProps {
  onLoginSuccess?: () => void
}

export default function Login({ onLoginSuccess }: LoginProps = {}) {
  const [mode, setMode] = useState<Mode>('login')
  const [form, setForm] = useState<FormState>(initialForm)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const updateField = (key: keyof FormState, value: string) => {
    setForm((prev) => ({ ...prev, [key]: value }))
    setError('')
    setSuccess('')
  }

  const switchMode = (next: Mode) => {
    setMode(next)
    setForm(initialForm)
    setError('')
    setSuccess('')
  }

  const validate = (): string | null => {
    if (mode === 'login') {
      if (!form.username.trim()) return '请输入用户名'
      if (!form.password) return '请输入密码'
      return null
    }
    if (mode === 'register') {
      if (!form.username.trim()) return '请输入用户名'
      if (form.username.length < 3) return '用户名至少 3 个字符'
      if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) return '邮箱格式不正确'
      if (form.password.length < 6) return '密码至少 6 个字符'
      if (form.password !== form.confirmPassword) return '两次输入的密码不一致'
      return null
    }
    // reset
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) return '邮箱格式不正确'
    if (form.password.length < 6) return '新密码至少 6 个字符'
    if (form.password !== form.confirmPassword) return '两次输入的密码不一致'
    return null
  }

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    const err = validate()
    if (err) {
      setError(err)
      return
    }

    setLoading(true)
    setError('')
    setSuccess('')

    try {
      const payload =
        mode === 'login'
          ? { username: form.username, password: form.password }
          : mode === 'register'
            ? { username: form.username, email: form.email, password: form.password }
            : { email: form.email, newPassword: form.password }

      const endpoint =
        mode === 'login' ? API.login : mode === 'register' ? API.register : API.reset

      const res = await fetch(endpoint, {
        method: mode === 'reset' ? 'PATCH' : 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      })

      const data = await res.json().catch(() => ({}))

      if (!res.ok) {
        throw new Error(data?.message || `请求失败 (${res.status})`)
      }

      if (mode === 'login') {
        // 保存 access/refresh token 到 localStorage
        if (data?.access_token && data?.refresh_token) {
          saveTokens(data.access_token, data.refresh_token)
        }
        setSuccess('登录成功')
        // 通知父组件切换页面
        onLoginSuccess?.()
      } else if (mode === 'register') {
        setSuccess('注册成功，请登录')
        switchMode('login')
      } else {
        setSuccess('密码重置成功，请登录')
        switchMode('login')
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : '网络错误，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  const titleMap: Record<Mode, string> = {
    login: '登录',
    register: '注册账号',
    reset: '重置密码',
  }

  return (
    <div className="login-page">
      <form className="login-card" onSubmit={handleSubmit}>
        <h1 className="login-title">{titleMap[mode]}</h1>
        <p className="login-subtitle">页面测试</p>

        {error && <div className="login-msg login-msg-error">{error}</div>}
        {success && <div className="login-msg login-msg-success">{success}</div>}

        {(mode === 'login' || mode === 'register') && (
          <div className="login-field">
            <label>用户名</label>
            <input
              type="text"
              value={form.username}
              onChange={(e) => updateField('username', e.target.value)}
              placeholder="请输入用户名"
              autoComplete="username"
            />
          </div>
        )}

        {(mode === 'register' || mode === 'reset') && (
          <div className="login-field">
            <label>邮箱</label>
            <input
              type="email"
              value={form.email}
              onChange={(e) => updateField('email', e.target.value)}
              placeholder="请输入邮箱"
              autoComplete="email"
            />
          </div>
        )}

        <div className="login-field">
          <label>{mode === 'reset' ? '新密码' : '密码'}</label>
          <input
            type="password"
            value={form.password}
            onChange={(e) => updateField('password', e.target.value)}
            placeholder={mode === 'reset' ? '请输入新密码' : '请输入密码'}
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
          />
        </div>

        {(mode === 'register' || mode === 'reset') && (
          <div className="login-field">
            <label>确认密码</label>
            <input
              type="password"
              value={form.confirmPassword}
              onChange={(e) => updateField('confirmPassword', e.target.value)}
              placeholder="请再次输入密码"
              autoComplete="new-password"
            />
          </div>
        )}

        <button type="submit" className="login-submit" disabled={loading}>
          {loading ? '处理中…' : titleMap[mode]}
        </button>

        <div className="login-links">
          {mode === 'login' && (
            <>
              <button type="button" className="link-btn" onClick={() => switchMode('register')}>
                没有账号？去注册
              </button>
              <button type="button" className="link-btn" onClick={() => switchMode('reset')}>
                忘记密码？
              </button>
            </>
          )}
          {mode === 'register' && (
            <button type="button" className="link-btn" onClick={() => switchMode('login')}>
              已有账号？去登录
            </button>
          )}
          {mode === 'reset' && (
            <button type="button" className="link-btn" onClick={() => switchMode('login')}>
              返回登录
            </button>
          )}
        </div>
      </form>
    </div>
  )
}
