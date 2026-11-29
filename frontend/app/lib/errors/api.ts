import { isAxiosError } from "axios"

import { AdminApiError } from "~/lib/api/admin"

export function isNotFoundError(err: unknown): boolean {
  if (isAxiosError(err) && err.response?.status === 404) return true
  if (err instanceof AdminApiError && err.code === 404) return true
  return false
}

export function formatApiErrorMessage(err: unknown, fallback: string): string {
  if (isAxiosError(err)) {
    if (err.code === "ERR_NETWORK") {
      return "网络异常"
    }
    const data = err.response?.data
    if (typeof data === "string" && data.trim()) return data.trim()
    if (data && typeof data === "object") {
      const d = data as Record<string, unknown>
      if (typeof d.msg === "string" && d.msg) return d.msg
      if (typeof d.message === "string" && d.message) return d.message
      if (typeof d.error === "string" && d.error) return d.error
      if (typeof d.detail === "string" && d.detail) return d.detail
      if (d.data && typeof d.data === "object") {
        const inner = d.data as Record<string, unknown>
        if (typeof inner.msg === "string" && inner.msg) return inner.msg
        if (typeof inner.message === "string" && inner.message)
          return inner.message
      }
    }
    const s = err.response?.status
    if (s === 401) return "未授权或登录已失效"
    if (s === 400) return "请求无效"
    if (s === 500) return "服务器错误"
    if (s) return `请求失败（HTTP ${s}）`
  }
  if (err instanceof Error && err.message) return err.message
  return fallback
}
