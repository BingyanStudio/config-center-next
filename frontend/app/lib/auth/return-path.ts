const KEY = "config-center-auth-return-to"
const SESSION_REFRESH_KEY = "config-center-session-refresh"

export function requestSessionRefresh() {
  sessionStorage.setItem(SESSION_REFRESH_KEY, "1")
}

export function isSessionRefreshRequested(): boolean {
  if (typeof window === "undefined") return false
  try {
    return sessionStorage.getItem(SESSION_REFRESH_KEY) === "1"
  } catch {
    return false
  }
}

export function clearSessionRefreshRequest() {
  try {
    sessionStorage.removeItem(SESSION_REFRESH_KEY)
  } catch {
    /* */
  }
}

function isSafeInternalPath(p: string): boolean {
  if (!p.startsWith("/") || p.startsWith("//")) return false
  if (p.includes("://")) return false
  return true
}

export function setAuthReturnPath(path: string) {
  if (typeof window === "undefined" || !isSafeInternalPath(path)) return
  try {
    sessionStorage.setItem(KEY, path)
  } catch {
    /* */
  }
}

export function consumeAuthReturnPath(): string {
  if (typeof window === "undefined") return "/"
  try {
    const p = sessionStorage.getItem(KEY)
    sessionStorage.removeItem(KEY)
    if (p && isSafeInternalPath(p)) return p
  } catch {
    /* */
  }
  return "/"
}
