import { SkeletonBox } from "skullet/react"

export function ValueSkeleton({ width = "5rem" }: { width?: string }) {
  return (
    <span
      className="inline-flex max-w-full align-middle"
      role="status"
      aria-label="加载中"
    >
      <span aria-hidden="true" className="max-w-full">
        <SkeletonBox width={width} height="0.875rem" radius="0.25rem" />
      </span>
    </span>
  )
}
