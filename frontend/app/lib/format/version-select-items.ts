import type { ApplicationVersion } from "~/types/version"

export function buildVersionSelectItems(
  versions: ApplicationVersion[],
  currentName: string | undefined
): { label: string; value: string }[] {
  const names = new Set(versions.map((v) => v.name))
  const sorted = [...versions.map((v) => v.name)].sort((a, b) =>
    a.localeCompare(b)
  )
  if (currentName && !names.has(currentName)) {
    sorted.push(currentName)
  }
  return sorted.map((name) => ({
    label: names.has(name) ? name : `${name}（已不存在）`,
    value: name,
  }))
}
