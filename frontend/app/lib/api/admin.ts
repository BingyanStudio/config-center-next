import type { AdminApiEnvelope } from "~/types/admin-api"

export class AdminApiError extends Error {
  readonly code: number

  constructor(message: string, code: number) {
    super(message)
    this.name = "AdminApiError"
    this.code = code
  }
}

export function unwrapAdminData<T>(body: unknown): T {
  if (body == null || typeof body !== "object") {
    throw new AdminApiError("响应格式无效", -1)
  }
  const b = body as Partial<AdminApiEnvelope<T>>
  if (typeof b.code !== "number") {
    throw new AdminApiError("响应缺少 code", -1)
  }
  const ok = b.code === 200
  if (!ok) {
    const msg =
      typeof b.message === "string" && b.message.length > 0
        ? b.message
        : "请求失败"
    throw new AdminApiError(msg, b.code)
  }
  return b.data as T
}
