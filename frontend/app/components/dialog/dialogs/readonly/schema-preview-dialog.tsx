"use client"

import {
  PreviewDialogLayout,
  PreviewDialogQueryBody,
} from "~/components/dialog/layout/dialog-layout"
import { CodeEditor } from "~/components/ui/code-editor"
import { useSchemaQuery } from "~/hooks/use-schemas"

export interface SchemaPreviewDialogProps {
  appName: string
  schemaName: string
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function SchemaPreviewDialog({
  appName,
  schemaName,
  open,
  onOpenChange,
}: SchemaPreviewDialogProps) {
  const q = useSchemaQuery(appName, schemaName, {
    enabled: open && Boolean(appName && schemaName),
  })

  return (
    <PreviewDialogLayout
      open={open}
      onOpenChange={onOpenChange}
      titleClassName="truncate pr-8"
      title={<>Schema：{schemaName || "—"}</>}
      description={null}
    >
      <PreviewDialogQueryBody
        isPending={q.isPending}
        loadingVariant="schema-preview"
        isError={q.isError}
        error={q.error}
        fallbackMessage="加载 Schema 失败"
      >
        {q.data ? (
          <div className="flex flex-col gap-3">
            {q.data.comment ? (
              <p className="text-sm text-muted-foreground">
                <span className="font-medium text-foreground">备注：</span>
                {q.data.comment}
              </p>
            ) : null}
            <CodeEditor
              value={q.data.value ?? "—"}
              onChange={() => {}}
              language="json"
              disabled
              height={420}
            />
          </div>
        ) : null}
      </PreviewDialogQueryBody>
    </PreviewDialogLayout>
  )
}
