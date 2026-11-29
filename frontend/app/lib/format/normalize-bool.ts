/** 将接口可能返回的 0/1、"true"/"false" 等与表单状态统一为 boolean */
export function normalizeBool(value: unknown): boolean {
  if (value === true || value === 1 || value === "1" || value === "true") {
    return true
  }
  return false
}
