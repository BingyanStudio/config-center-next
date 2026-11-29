import type { ReactNode } from "react"

import { TableCell } from "~/components/ui/table"
import { cn } from "~/lib/utils"


export function PageRoot({
  children,
  className,
}: {
  children: ReactNode
  className?: string
}) {
  return <div className={cn("px-2 pb-6", className)}>{children}</div>
}

export function PageBar({
  left,
  right,
  className,
}: {
  left: ReactNode
  right?: ReactNode
  className?: string
}) {
  return (
    <div
      className={cn(
        "sticky top-0 z-50 flex items-center justify-between gap-4 border-b border-border bg-background px-2 py-1",
        className
      )}
    >
      <div className="flex min-w-0 flex-1 items-center gap-2">{left}</div>
      {right ? (
        <div className="flex shrink-0 flex-wrap items-center justify-center gap-2">
          {right}
        </div>
      ) : null}
    </div>
  )
}

export function TableFrame({
  children,
  className,
}: {
  children: ReactNode
  className?: string
}) {
  return (
    <div
      className={cn(
        "mt-2 overflow-x-auto rounded-lg border border-border",
        className
      )}
    >
      {children}
    </div>
  )
}

export function PageTableCard({
  toolbar,
  children,
  className,
}: {
  toolbar: ReactNode
  children: ReactNode
  className?: string
}) {
  return (
    <div
      className={cn(
        "mt-2 overflow-hidden rounded-lg border border-border",
        className
      )}
    >
      <div className="sticky top-0 z-0 flex w-full min-w-0 items-center justify-between gap-4 border-b border-border bg-background px-2 py-1">
        {toolbar}
      </div>
      <div className="overflow-x-auto">{children}</div>
    </div>
  )
}


export function KvColumns() {
  return (
    <colgroup>
      <col className="w-44 sm:w-48" />
      <col />
    </colgroup>
  )
}

export function KvCell({
  children,
  wrap,
  className,
}: {
  children: ReactNode
  wrap?: boolean
  className?: string
}) {
  return (
    <TableCell
      className={cn(
        "align-middle",
        wrap ? "min-w-0 whitespace-normal wrap-break-word" : "min-w-0",
        className
      )}
    >
      {wrap ? (
        <span className="block min-h-5 py-0.5">{children}</span>
      ) : (
        <span className="inline-flex min-h-5 items-center">{children}</span>
      )}
    </TableCell>
  )
}
