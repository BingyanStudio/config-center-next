"use client"

import { useRef } from "react"

import { useMediaQuery } from "~/hooks/use-media-query"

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
