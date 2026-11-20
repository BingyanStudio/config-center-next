export function previewLongText(value: string, max = 800) {
  const t = value.trim()
  return t.length <= max ? t : `${t.slice(0, max)}…`
}
