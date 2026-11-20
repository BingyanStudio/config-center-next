import { useLayoutEffect, useRef, type RefObject } from "react"
import { useLocation } from "react-router"

const STORAGE_KEY = "config-center-main-scroll-positions"
const MAX_ENTRIES = 100

function readPositions(): Map<string, number> {
  try {
    const value: unknown = JSON.parse(
      sessionStorage.getItem(STORAGE_KEY) ?? "[]"
    )
    if (!Array.isArray(value)) return new Map()
    return new Map(
      value
        .filter(
          (entry): entry is [string, number] =>
            Array.isArray(entry) &&
            typeof entry[0] === "string" &&
            typeof entry[1] === "number" &&
            Number.isFinite(entry[1]) &&
            entry[1] >= 0
        )
        .slice(-MAX_ENTRIES)
    )
  } catch {
    return new Map()
  }
}

export function useMainScrollRestoration(ref: RefObject<HTMLElement | null>) {
  const location = useLocation()
  const positions = useRef<Map<string, number> | null>(null)
  // History keys distinguish search/hash changes without persisting URLs or OAuth codes.
  const key = `${location.key}:${location.pathname}`

  useLayoutEffect(() => {
    const element = ref.current
    if (!element) return
    const saved = positions.current ?? readPositions()
    positions.current = saved
    const target = saved.get(key) ?? 0
    let restoring = target > 0
    let observer: ResizeObserver | undefined

    function persist() {
      try {
        sessionStorage.setItem(
          STORAGE_KEY,
          JSON.stringify([...saved].slice(-MAX_ENTRIES))
        )
      } catch {
        // Scrolling still works when browser storage is unavailable.
      }
    }

    function remember() {
      if (restoring) return
      saved.delete(key)
      saved.set(key, element!.scrollTop)
      if (saved.size > MAX_ENTRIES) saved.delete(saved.keys().next().value!)
    }

    function restore() {
      element!.scrollTo({ top: target, behavior: "instant" })
      if (element!.scrollHeight - element!.clientHeight >= target - 1) {
        restoring = false
        observer?.disconnect()
      }
    }

    function cancelRestoration() {
      restoring = false
      observer?.disconnect()
    }

    function handlePageHide() {
      remember()
      persist()
    }

    if (restoring && typeof ResizeObserver !== "undefined") {
      observer = new ResizeObserver(restore)
      if (element.firstElementChild) observer.observe(element.firstElementChild)
      observer.observe(element)
    }
    restore()
    element.addEventListener("scroll", remember, { passive: true })
    element.addEventListener("wheel", cancelRestoration, { passive: true })
    element.addEventListener("touchstart", cancelRestoration, { passive: true })
    element.addEventListener("pointerdown", cancelRestoration, {
      passive: true,
    })
    element.addEventListener("keydown", cancelRestoration)
    window.addEventListener("pagehide", handlePageHide)

    return () => {
      observer?.disconnect()
      element.removeEventListener("scroll", remember)
      element.removeEventListener("wheel", cancelRestoration)
      element.removeEventListener("touchstart", cancelRestoration)
      element.removeEventListener("pointerdown", cancelRestoration)
      element.removeEventListener("keydown", cancelRestoration)
      window.removeEventListener("pagehide", handlePageHide)
      persist()
    }
  }, [key, ref])
}
