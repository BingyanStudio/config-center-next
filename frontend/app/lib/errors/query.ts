/** 查询失败时抛出，由路由 ErrorBoundary 统一展示 */
export function throwIfQueryError(isError: boolean, error: unknown): void {
  if (isError && error != null) {
    throw error
  }
}
