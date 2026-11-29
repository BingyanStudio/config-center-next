export interface AdminApiEnvelope<T> {
  code: number
  message: string
  data: T
}
