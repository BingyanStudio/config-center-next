export function formatConfigCell(value: unknown, raw: string): string {
  if (typeof value === "string") return value
  if (value != null && typeof value === "object") {
    try {
      return JSON.stringify(value, null, 2)
    } catch {
      return raw
    }
  }
  return raw
}

export function previewLongText(value: string, max = 800) {
  const t = value.trim()
  return t.length <= max ? t : `${t.slice(0, max)}…`
}
