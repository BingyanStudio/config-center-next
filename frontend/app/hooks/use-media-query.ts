"use client"

import { useRef, useSyncExternalStore } from "react"

/**
 * 同步 matchMedia，适用于响应式 Dialog / Drawer 等（含 SSR：服务端视为 false）。
 */
export function useMediaQuery(query: string): boolean {
  return useSyncExternalStore(
    (onChange) => {
      if (typeof window === "undefined") return () => {}
      const mq = window.matchMedia(query)
      mq.addEventListener("change", onChange)
      return () => mq.removeEventListener("change", onChange)
    },
    () => window.matchMedia(query).matches,
    () => false
  )
}

export function useLockedMediaQuery(query: string, lock: boolean): boolean {
  const matches = useMediaQuery(query)
  const lockedRef = useRef<boolean | null>(null)

  if (lock) {
    if (lockedRef.current === null) {
      lockedRef.current = matches
    }
  } else {
    lockedRef.current = null
  }

  return lock && lockedRef.current !== null ? lockedRef.current : matches
}
