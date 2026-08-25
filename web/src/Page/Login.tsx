import { useState } from 'react'
import { Form, Input, Button, message } from 'antd'
import { saveTokens } from '../utils/auth'

type Mode = 'login' | 'register' | 'reset'

interface LoginProps {
  onLoginSuccess?: () => void
  onGuestLogin?: () => void
}

const API = {
  login: '/api/v1/sessions',
  register: '/api/v1/users',
  reset: '/api/v1/users/password',
}

export default function Login({ onLoginSuccess, onGuestLogin }: LoginProps = {}) {
  const [mode, setMode] = useState<Mode>('login')
  const [loading, setLoading] = useState(false)
  const [form] = Form.useForm()

  const titleMap: Record<Mode, string> = {
    login: '登录',
    register: '注册账号',
    reset: '重置密码',
  }

  const switchMode = (next: Mode) => {
    setMode(next)
    form.resetFields()
  }

  const onFinish = async (values: Record<string, string>) => {
    setLoading(true)
    try {
      const payload =
        mode === 'login'
          ? { username: values.username, password: values.password }
          : mode === 'register'
            ? { username: values.username, email: values.email, password: values.password }
            : { email: values.email, newPassword: values.password }

      const endpoint = mode === 'login' ? API.login : mode === 'register' ? API.register : API.reset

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
        if (data?.access_token && data?.refresh_token) {
          saveTokens(data.access_token, data.refresh_token)
        }
        message.success('登录成功')
        onLoginSuccess?.()
      } else if (mode === 'register') {
        message.success('注册成功，请登录')
        switchMode('login')
      } else {
        message.success('密码重置成功，请登录')
        switchMode('login')
      }
    } catch (e) {
      message.error(e instanceof Error ? e.message : '网络错误，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div
      style={{
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        padding: 24,
        background: 'linear-gradient(135deg, #6a8dff 0%, #4453a8 100%)',
      }}
    >
      <div
        style={{
          width: '100%',
          maxWidth: 380,
          background: '#fff',
          borderRadius: 12,
          padding: '36px 32px',
          boxShadow: '0 12px 40px rgba(0, 0, 0, 0.18)',
        }}
      >
        <h1 style={{ margin: 0, fontSize: 24, fontWeight: 600, color: '#1f2430', textAlign: 'center' }}>
          {titleMap[mode]}
        </h1>
        <p style={{ margin: '8px 0 16px', fontSize: 13, color: '#8a8f9c', textAlign: 'center' }}>页面测试</p>

        <Form form={form} layout="vertical" onFinish={onFinish} preserve={false}>
          {(mode === 'login' || mode === 'register') && (
            <Form.Item
              label="用户名"
              name="username"
              rules={[
                { required: true, message: '请输入用户名' },
                ...(mode === 'register' ? [{ min: 3, message: '用户名至少 3 个字符' }] : []),
              ]}
            >
              <Input placeholder="请输入用户名" autoComplete="username" />
            </Form.Item>
          )}

          {(mode === 'register' || mode === 'reset') && (
            <Form.Item
              label="邮箱"
              name="email"
              rules={[
                { required: true, message: '请输入邮箱' },
                { type: 'email', message: '邮箱格式不正确' },
              ]}
            >
              <Input placeholder="请输入邮箱" autoComplete="email" />
            </Form.Item>
          )}

          <Form.Item
            label={mode === 'reset' ? '新密码' : '密码'}
            name="password"
            rules={[
              { required: true, message: '请输入密码' },
              ...(mode !== 'login' ? [{ min: 6, message: '密码至少 6 个字符' }] : []),
            ]}
          >
            <Input.Password
              placeholder={mode === 'reset' ? '请输入新密码' : '请输入密码'}
              autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
            />
          </Form.Item>

          {(mode === 'register' || mode === 'reset') && (
            <Form.Item
              label="确认密码"
              name="confirmPassword"
              dependencies={['password']}
              rules={[
                { required: true, message: '请再次输入密码' },
                ({ getFieldValue }) => ({
                  validator(_, value) {
                    if (!value || getFieldValue('password') === value) return Promise.resolve()
                    return Promise.reject(new Error('两次输入的密码不一致'))
                  },
                }),
              ]}
            >
              <Input.Password placeholder="请再次输入密码" autoComplete="new-password" />
            </Form.Item>
          )}

          <Form.Item style={{ marginBottom: 8 }}>
            <Button type="primary" htmlType="submit" loading={loading} block>
              {titleMap[mode]}
            </Button>
          </Form.Item>

          {mode === 'login' && (
            <Form.Item style={{ marginBottom: 0 }}>
              <Button
                block
                onClick={() => onGuestLogin?.()}
                style={{ background: '#a8449b', borderColor: '#a8449b', color: '#fff' }}
              >
                游客登录
              </Button>
            </Form.Item>
          )}
        </Form>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 4, alignItems: 'center', marginTop: 8 }}>
          {mode === 'login' && (
            <>
              <Button type="link" size="small" onClick={() => switchMode('register')}>
                没有账号？去注册
              </Button>
              <Button type="link" size="small" onClick={() => switchMode('reset')}>
                忘记密码？
              </Button>
            </>
          )}
          {mode === 'register' && (
            <Button type="link" size="small" onClick={() => switchMode('login')}>
              已有账号？去登录
            </Button>
          )}
          {mode === 'reset' && (
            <Button type="link" size="small" onClick={() => switchMode('login')}>
              返回登录
            </Button>
          )}
        </div>
      </div>
    </div>
  )
}
