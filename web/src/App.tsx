import { useState } from 'react'
import { ConfigProvider, App as AntdApp } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { useIsMobile } from './hooks/useIsMobile'
import { isLoggedIn } from './utils/auth'
import Home from './Page/Home'
import Login from './Page/Login'
import './App.css'

function App() {
  // 引用 hook 保留响应式断点逻辑统一（Home 内部亦使用）
  const _isMobile = useIsMobile()
  void _isMobile

  // loggedIn: 已登录（有 access/refresh token）
  // isGuest: 游客模式（无 token，只读浏览）
  const [loggedIn, setLoggedIn] = useState(() => isLoggedIn())
  const [isGuest, setIsGuest] = useState(false)

  // 进入主页的条件：已登录 或 游客模式
  const showHome = loggedIn || isGuest

  return (
    <ConfigProvider
      locale={zhCN}
      theme={{
        token: {
          colorPrimary: '#4453a8',
          borderRadius: 8,
        },
      }}
    >
      <AntdApp>
        {showHome ? (
          <Home
            isGuest={isGuest}
            onLogout={() => {
              setLoggedIn(false)
              setIsGuest(false)
            }}
          />
        ) : (
          <Login
            onLoginSuccess={() => setLoggedIn(true)}
            onGuestLogin={() => setIsGuest(true)}
          />
        )}
      </AntdApp>
    </ConfigProvider>
  )
}

export default App
