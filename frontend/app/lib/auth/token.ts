export function extractTokenFromLoginResponse(data: unknown): string | null {
  if (data == null || typeof data !== "object") return null
  const d = data as Record<string, unknown>
  if (d.code !== 200) return null
  if (typeof d.data !== "string" || d.data.length === 0) return null
  return d.data
}

/** Read display information only; JWT validation and authorization stay on the server. */
function readTokenPayload(
  token: string | null
): Record<string, unknown> | null {
  if (!token) return null

  try {
    const parts = token.split(".")
    if (parts.length !== 3) return null
    const base64 = parts[1].replace(/-/g, "+").replace(/_/g, "/")
    const padded = base64.padEnd(Math.ceil(base64.length / 4) * 4, "=")
    const bytes = Uint8Array.from(atob(padded), (char) => char.charCodeAt(0))
    const payload: unknown = JSON.parse(new TextDecoder().decode(bytes))
    if (!payload || typeof payload !== "object" || Array.isArray(payload)) {
      return null
    }
    return payload as Record<string, unknown>
  } catch {
    return null
  }
}

export function getNicknameFromToken(token: string | null): string | null {
  const nick = readTokenPayload(token)?.nick
  return typeof nick === "string" ? nick.trim() || null : null
}

export function getTokenExpiresAt(token: string | null): number | null {
  const exp = readTokenPayload(token)?.exp
  if (typeof exp !== "number" || !Number.isFinite(exp)) return null
  const milliseconds = exp * 1000
  return Number.isNaN(new Date(milliseconds).getTime()) ? null : milliseconds
}
