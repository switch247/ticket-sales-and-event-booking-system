import { useCallback, useEffect, useMemo, useState, type ReactNode } from "react"

import {
  AuthContext,
  type AuthContextValue,
  type AuthStatus,
} from "@/app/auth-context"
import {
  authApi,
  type LoginInput,
  type OrganizerProfile,
  type RegisterInput,
  type User,
} from "@/lib/auth-api"
import { AUTH_EXPIRED_EVENT } from "@/lib/api"
import { clearAccessToken, setAccessToken } from "@/lib/auth-token"

async function loadOrganizer(user: User): Promise<OrganizerProfile | null> {
  if (user.role !== "organizer") return null
  try {
    return await authApi.organizerMe()
  } catch {
    return null
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<AuthStatus>("loading")
  const [user, setUser] = useState<User | null>(null)
  const [organizer, setOrganizer] = useState<OrganizerProfile | null>(null)

  useEffect(() => {
    let active = true

    async function bootstrap() {
      try {
        const result = await authApi.refresh()
        if (!active) return
        setAccessToken(result.access_token)
        setUser(result.user)
        setOrganizer(await loadOrganizer(result.user))
        setStatus("authenticated")
      } catch {
        if (!active) return
        clearAccessToken()
        setUser(null)
        setOrganizer(null)
        setStatus("anonymous")
      }
    }

    void bootstrap()
    const handleExpired = () => {
      if (!active) return
      clearAccessToken()
      setUser(null)
      setOrganizer(null)
      setStatus("anonymous")
    }
    window.addEventListener(AUTH_EXPIRED_EVENT, handleExpired)
    return () => {
      active = false
      window.removeEventListener(AUTH_EXPIRED_EVENT, handleExpired)
    }
  }, [])

  const login = useCallback(async (input: LoginInput) => {
    const result = await authApi.login(input)
    setAccessToken(result.access_token)
    setUser(result.user)
    setOrganizer(await loadOrganizer(result.user))
    setStatus("authenticated")
    return result.user
  }, [])

  const register = useCallback(async (input: RegisterInput) => {
    const result = await authApi.register(input)
    setAccessToken(result.access_token)
    setUser(result.user)
    setOrganizer(await loadOrganizer(result.user))
    setStatus("authenticated")
    return result.user
  }, [])

  const logout = useCallback(async () => {
    try {
      await authApi.logout()
    } finally {
      clearAccessToken()
      setUser(null)
      setOrganizer(null)
      setStatus("anonymous")
    }
  }, [])

  const refreshUser = useCallback(async () => {
    const current = await authApi.me()
    setUser(current)
    setOrganizer(await loadOrganizer(current))
  }, [])

  const value = useMemo<AuthContextValue>(
    () => ({ status, user, organizer, login, register, logout, refreshUser }),
    [status, user, organizer, login, register, logout, refreshUser],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
