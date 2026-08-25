import { useEffect, useState } from 'react'
import { Layout, Menu, Drawer, Avatar, Button } from 'antd'
import { MenuOutlined, LogoutOutlined } from '@ant-design/icons'
import { useIsMobile } from '../hooks/useIsMobile'
import { authFetch, clearTokens, getRefreshToken } from '../utils/auth'
import UserView from './view/UserView'
import About from './view/About'
import MemberView from './view/MemberView'
import HomeView from './view/HomeView'

const { Header, Sider } = Layout

type NavItem = { key: string; label: string; icon: string }

const NAV_ITEMS: NavItem[] = [
  { key: 'home', label: '首页', icon: '🏠' },
  { key: 'members', label: '成员列表', icon: '👥' },
  { key: 'users', label: '用户管理', icon: '👤' },
  { key: 'about', label: '关于', icon: 'ℹ️' },
]

interface HomeProps {
  isGuest?: boolean
  onLogout?: () => void
}

export default function Home({ isGuest = false, onLogout }: HomeProps = {}) {
  const isMobile = useIsMobile()
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const [activeKey, setActiveKey] = useState('home')
  const [me, setMe] = useState<{ username: string; email: string } | null>(null)

  // 进入主页时拉取当前登录用户信息（验证 access token）
  // 游客模式跳过拉取，直接显示「游客」
  useEffect(() => {
    if (isGuest) return
    void (async () => {
      try {
        const res = await authFetch('/api/v1/users/me')
        if (!res.ok) {
          onLogout?.()
          return
        }
        const data = await res.json()
        setMe({ username: data.username, email: data.email })
      } catch {
        onLogout?.()
      }
    })()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const handleNavClick = (key: string) => {
    setActiveKey(key)
    if (isMobile) setSidebarOpen(false)
  }

  // 登出：调后端吊销 refresh token，清本地 token，切回登录页
  // 游客模式无 token，直接切回登录页
  const handleLogout = async () => {
    if (!isGuest) {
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
    }
    onLogout?.()
  }

  const displayName = isGuest ? '游客' : (me?.username ?? '用户')
  const avatarChar = displayName.charAt(0).toUpperCase()

  const menuItems = NAV_ITEMS.map((item) => ({
    key: item.key,
    icon: <span>{item.icon}</span>,
    label: item.label,
  }))

  const menu = (
    <Menu
      mode="inline"
      selectedKeys={[activeKey]}
      items={menuItems}
      onClick={({ key }) => handleNavClick(key)}
      style={{ borderRight: 0, height: '100%' }}
    />
  )

  // 根据 activeKey 渲染对应内容
  const renderContent = () => {
    switch (activeKey) {
      case 'users':
        return <UserView isGuest={isGuest} />
      case 'members':
        return <MemberView />
      case 'about':
        return <About />
      case 'home':
        return <HomeView isGuest={isGuest} me={me} />
      default:
        return null
    }
  }

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 12,
          background: '#4453a8',
          padding: '0 20px',
        }}
      >
        {isMobile && (
          <Button
            type="text"
            icon={<MenuOutlined style={{ color: '#fff', fontSize: 18 }} />}
            onClick={() => setSidebarOpen(true)}
          />
        )}
        <div style={{ color: '#fff', fontSize: 18, fontWeight: 600, flex: 1 }}>测试平台</div>
        <span style={{ color: '#fff', fontSize: 14 }}>{displayName}</span>
        <Avatar style={{ background: '#fff', color: '#4453a8', fontWeight: 600 }}>
          {avatarChar}
        </Avatar>
        <Button
          type="text"
          icon={<LogoutOutlined style={{ color: '#fff' }} />}
          onClick={handleLogout}
        >
          <span style={{ color: '#fff' }}>{isGuest ? '登录' : '登出'}</span>
        </Button>
      </Header>

      <Layout>
        {!isMobile && (
          <Sider width={220} theme="light" style={{ background: '#fff' }}>
            {menu}
          </Sider>
        )}

        <Drawer
          open={isMobile && sidebarOpen}
          onClose={() => setSidebarOpen(false)}
          placement="left"
          width={220}
          styles={{ body: { padding: 0 } }}
        >
          {menu}
        </Drawer>

        <Layout style={{ padding: 24 }}>
          {renderContent()}
        </Layout>
      </Layout>
    </Layout>
  )
}
