"use client"

import {
  PreviewDialogLayout,
  PreviewDialogQueryBody,
} from "~/components/dialog/layout/dialog-layout"
import { useClientConfigQuery } from "~/hooks/use-client-configs"
import { formatConfigCell } from "~/lib/format/format-config-cell"

export interface ClientConfigDetailDialogProps {
  appName: string
  configName: string | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function ClientConfigDetailDialog({
  appName,
  configName,
  open,
  onOpenChange,
}: ClientConfigDetailDialogProps) {
  const q = useClientConfigQuery(appName, configName ?? undefined, {
    enabled: open && Boolean(appName && configName),
  })

  return (
    <PreviewDialogLayout
      open={open}
      onOpenChange={onOpenChange}
      title={
        <>
          配置详情
          {configName ? (
            <span className="text-muted-foreground">/{configName}</span>
          ) : null}
        </>
      }
    >
      <PreviewDialogQueryBody
        isPending={q.isPending}
        isError={q.isError}
        error={q.error}
      >
        {q.data ? (
          <div className="flex flex-col gap-3 text-sm">
            <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
              <dt className="text-muted-foreground">类型</dt>
              <dd>{q.data.type}</dd>
              <dt className="text-muted-foreground">Schema</dt>
              <dd>{q.data.schema_name || "—"}</dd>
              <dt className="text-muted-foreground">备注</dt>
              <dd className="wrap-break-word">{q.data.comment || "—"}</dd>
            </dl>
            <div className="h-[min(48dvh,400px)] overflow-auto rounded-md border border-border bg-muted/40">
              <pre className="p-3 text-sm wrap-break-word whitespace-pre-wrap">
                {formatConfigCell(q.data.value, q.data.value ?? "")}
              </pre>
            </div>
          </div>
        ) : null}
      </PreviewDialogQueryBody>
    </PreviewDialogLayout>
  )
}
