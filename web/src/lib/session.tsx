import { createContext, use, useCallback, useEffect, useState, type ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router'
import { getMe } from './api'
import type { Me } from './types'

interface Session {
  me: Me | null
  loading: boolean
  refresh: () => Promise<void>
  /** Update the local list of seen tours right away (the API call is made separately). */
  setTourSeen: (key: string, seen: boolean) => void
}

const SessionContext = createContext<Session | null>(null)

export function SessionProvider({ children }: { children: ReactNode }) {
  const [me, setMe] = useState<Me | null>(null)
  const [loading, setLoading] = useState(true)

  const refresh = useCallback(async () => {
    try {
      setMe(await getMe())
    } catch {
      setMe(null)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void refresh()
  }, [refresh])

  const setTourSeen = useCallback((key: string, seen: boolean) => {
    setMe((m) => {
      if (!m) return m
      const rest = m.tours_seen.filter((k) => k !== key)
      return { ...m, tours_seen: seen ? [...rest, key] : rest }
    })
  }, [])

  return <SessionContext value={{ me, loading, refresh, setTourSeen }}>{children}</SessionContext>
}

export function useSession(): Session {
  const s = use(SessionContext)
  if (!s) throw new Error('useSession outside SessionProvider')
  return s
}

/** Renders children only when signed in; otherwise sends the user to /login and back. */
export function RequireLogin({ children }: { children: ReactNode }) {
  const { me, loading } = useSession()
  const loc = useLocation()
  if (loading) return <PageSpinner />
  if (!me) {
    const returnTo = loc.pathname + loc.search
    return <Navigate to={`/login?return_to=${encodeURIComponent(returnTo)}`} replace />
  }
  return children
}

export function PageSpinner() {
  return (
    <div className="flex min-h-[50vh] items-center justify-center" role="status" aria-label="Loading">
      <div className="kc-spinner" />
    </div>
  )
}
