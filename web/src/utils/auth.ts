// Token 存取与带鉴权的 fetch 封装
// 配合后端 session/refresh token 机制：
//   - access token 过期返回 401 → 自动用 refresh token 换新 access 并重试一次

const ACCESS_TOKEN_KEY = 'access_token'
const REFRESH_TOKEN_KEY = 'refresh_token'

export function saveTokens(accessToken: string, refreshToken: string) {
  localStorage.setItem(ACCESS_TOKEN_KEY, accessToken)
  localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken)
}

export function getAccessToken(): string | null {
  return localStorage.getItem(ACCESS_TOKEN_KEY)
}

export function getRefreshToken(): string | null {
  return localStorage.getItem(REFRESH_TOKEN_KEY)
}

export function clearTokens() {
  localStorage.removeItem(ACCESS_TOKEN_KEY)
  localStorage.removeItem(REFRESH_TOKEN_KEY)
}

export function isLoggedIn(): boolean {
  return !!getAccessToken()
}

// 用 refresh token 换新 access token，成功返回 true
async function refreshAccessToken(): Promise<boolean> {
  const refreshToken = getRefreshToken()
  if (!refreshToken) return false

  try {
    const res = await fetch('/api/v1/sessions/refresh', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken }),
    })
    if (!res.ok) return false
    const data = await res.json()
    if (!data?.access_token) return false
    // refresh 接口不返回新 refresh token，沿用旧的
    saveTokens(data.access_token, refreshToken)
    return true
  } catch {
    return false
  }
}

export interface AuthFetchOptions extends RequestInit {
  // 标记此次请求是否为内部 refresh 重试，避免无限递归
  _retry?: boolean
}

// authFetch：自动带 Authorization 头；401 时尝试 refresh 并重试一次
export async function authFetch(
  url: string,
  options: AuthFetchOptions = {},
): Promise<Response> {
  const token = getAccessToken()
  const isFormData = typeof FormData !== 'undefined' && options.body instanceof FormData
  const headers: Record<string, string> = {
    // FormData 时由浏览器自动设置 multipart Content-Type（含 boundary），不能手动指定
    ...(isFormData ? {} : { 'Content-Type': 'application/json' }),
    ...(options.headers as Record<string, string> | undefined),
  }
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  let res = await fetch(url, { ...options, headers })

  // 401 且未重试过 → 尝试 refresh
  if (res.status === 401 && !options._retry) {
    const refreshed = await refreshAccessToken()
    if (refreshed) {
      // 用新 token 重试一次原请求
      const newToken = getAccessToken()
      const retryHeaders: Record<string, string> = {
        ...headers,
        Authorization: `Bearer ${newToken}`,
      }
      res = await fetch(url, { ...options, headers: retryHeaders, _retry: true } as RequestInit)
    }
  }

  return res
}
