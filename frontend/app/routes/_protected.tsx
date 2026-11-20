import { useEffect } from "react"
import { Outlet, useLocation, useNavigate } from "react-router"

import { Spinner } from "~/components/ui/spinner"
import { setAuthReturnPath } from "~/lib/auth/return-path"
import { useAuthStore } from "~/store"

export default function ProtectedLayout() {
  const navigate = useNavigate()
  const location = useLocation()
  const hydrated = useAuthStore((s) => s.hydrated)
  const adminToken = useAuthStore((s) => s.adminToken)
  const hydrateFromStorage = useAuthStore((s) => s.hydrateFromStorage)

  useEffect(() => {
    hydrateFromStorage()
  }, [hydrateFromStorage])

  useEffect(() => {
    if (!hydrated || adminToken) return
    setAuthReturnPath(location.pathname + location.search)
    navigate("/oauth", { replace: true })
  }, [hydrated, adminToken, location.pathname, location.search, navigate])

  if (!hydrated) {
    return (
      <div className="flex min-h-[min(50dvh,calc(100dvh-var(--topbar-height)-8rem))] flex-1 items-center justify-center">
        <Spinner className="size-8 text-muted-foreground" />
      </div>
    )
  }

  if (!adminToken) {
    return null
  }

  return <Outlet />
}
