import './App.css'
import { useState } from 'react'
import { useIsMobile } from './hooks/useIsMobile'
import { isLoggedIn } from './utils/auth'
import Home from './Page/Home'
import Login from './Page/Login'

function App() {
  const isMobile = useIsMobile()
  const [loggedIn, setLoggedIn] = useState(() => isLoggedIn())

  console.log('isMobile:', isMobile)

  return (
    <>
      {loggedIn ? (
        <Home onLogout={() => setLoggedIn(false)} />
      ) : (
        <Login onLoginSuccess={() => setLoggedIn(true)} />
      )}
    </>
  )
}

export default App
