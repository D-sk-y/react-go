import { useEffect, useState } from 'react'
import { useIsMobile } from '../hooks/useIsMobile'
import { authFetch, clearTokens, getRefreshToken } from '../utils/auth'
import '../css/Home.css'
import UserView from './view/UserView'
import About from './view/About'
import MemberView from './view/MemberView'

type NavItem = { key: string; label: string; icon: string }

const NAV_ITEMS: NavItem[] = [
  { key: 'dashboard', label: '仪表盘', icon: '📊' },
  { key: 'members', label: '成员列表', icon: '👥' },
  { key: 'users', label: '用户管理', icon: '👤' },
  { key: 'about', label: '关于', icon: 'ℹ️' },
]

interface HomeProps {
  onLogout?: () => void
}

export default function Home({ onLogout }: HomeProps = {}) {
  const isMobile = useIsMobile()
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const [activeKey, setActiveKey] = useState('dashboard')
  const [me, setMe] = useState<{ username: string; email: string } | null>(null)

  // 进入主页时拉取当前登录用户信息（验证 access token）
  useEffect(() => {
    void (async () => {
      try {
        const res = await authFetch('/api/v1/users/me')
        if (!res.ok) {
          // 拉取失败（refresh 也失败）→ 视为未登录
          onLogout?.()
          return
        }
        const data = await res.json()
        setMe({ username: data.username, email: data.email })
      } catch {
        onLogout?.()
      }
    })()
    // 仅在挂载时执行一次
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const handleNavClick = (key: string) => {
    setActiveKey(key)
    if (isMobile) setSidebarOpen(false)
  }

  // 登出：调后端吊销 refresh token，清本地 token，切回登录页
  const handleLogout = async () => {
    const refreshToken = getRefreshToken()
    if (refreshToken) {
      try {
        await authFetch('/api/v1/sessions', {
          method: 'DELETE',
          body: JSON.stringify({ refresh_token: refreshToken }),
        })
      } catch {
        // 忽略网络错误，仍本地登出
      }
    }
    clearTokens()
    onLogout?.()
  }

  const activeItem = NAV_ITEMS.find((n) => n.key === activeKey)
  const displayName = me?.username ?? '用户'
  const avatarChar = displayName.charAt(0).toUpperCase()

  // 根据 activeKey 渲染对应内容（JSX 只能放表达式，故用函数封装 switch 语句）
  const renderContent = () => {
    switch (activeKey) {
      case 'users':
        return <UserView />
      case 'members':
        return <MemberView />
      case 'about':
        return <About />
      case 'dashboard':
        return (
          <>
            <p>当前视图：<strong>{isMobile ? '移动端' : '桌面端'}</strong></p>
            {me && (
              <>
                <p>用户名：<strong>{me.username}</strong></p>
                <p>邮箱：<strong>{me.email}</strong></p>
              </>
            )}
          </>
        )
      default:
        return <p className="home-content-hint">「{activeItem?.label}」模块待开发。</p>
    }
  }

  return (
    <div className="home-layout">
      {/* 顶部状态栏（桌面与移动端共用） */}
      <header className="home-header">
        <div className="home-header-left">
          {isMobile && (
            <button
              className="home-menu-btn"
              onClick={() => setSidebarOpen((v) => !v)}
              aria-label="切换菜单"
            >
              <span className={`hamburger ${sidebarOpen ? 'open' : ''}`} />
            </button>
          )}
          <span className="home-title">测试平台</span>
        </div>
        <div className="home-header-right">
          <span className="home-user">{displayName}</span>
          <div className="home-avatar">{avatarChar}</div>
          <button className="home-logout-btn" onClick={handleLogout}>
            登出
          </button>
        </div>
      </header>

      <div className="home-body">
        {/* 侧边栏 */}
        <aside
          className={`home-sidebar ${isMobile ? 'mobile' : ''} ${isMobile && sidebarOpen ? 'open' : ''
            }`}
        >
          <nav className="home-nav">
            {NAV_ITEMS.map((item) => (
              <button
                key={item.key}
                className={`home-nav-item ${activeKey === item.key ? 'active' : ''}`}
                onClick={() => handleNavClick(item.key)}
              >
                <span className="home-nav-icon">{item.icon}</span>
                <span className="home-nav-label">{item.label}</span>
              </button>
            ))}
          </nav>
        </aside>

        {/* 移动端遮罩层 */}
        {isMobile && sidebarOpen && (
          <div className="home-overlay" onClick={() => setSidebarOpen(false)} />
        )}

        {/* 主内容区 */}
        <main className="home-main">
          <div className="home-main-header">
            <h2 className="home-main-title">{activeItem?.label ?? ''}</h2>
          </div>
          <div className="home-content">
            <div className="home-card">
              {/* 渲染对应内容 */}
              {renderContent()}
            </div>
          </div>
        </main>
      </div>
    </div>
  )
}
