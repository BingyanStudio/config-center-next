"use client"

import {
  PreviewDialogLayout,
  PreviewDialogQueryBody,
} from "~/components/dialog/layout/dialog-layout"
import { CodeEditor } from "~/components/ui/code-editor"
import { useClientConfigRawQuery } from "~/hooks/use-client-configs"

export interface ClientConfigRawDialogProps {
  appName: string
  configName: string | null
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function ClientConfigRawDialog({
  appName,
  configName,
  open,
  onOpenChange,
}: ClientConfigRawDialogProps) {
  const q = useClientConfigRawQuery(appName, configName ?? undefined, {
    enabled: open && Boolean(appName && configName),
  })

  return (
    <PreviewDialogLayout
      open={open}
      onOpenChange={onOpenChange}
      title={
        <>
          Raw 字符串
          {configName ? (
            <span className="text-muted-foreground">/{configName}</span>
          ) : null}
        </>
      }
    >
      <PreviewDialogQueryBody
        isPending={q.isPending}
        loadingVariant="raw"
        isError={q.isError}
        error={q.error}
      >
        {q.data !== undefined ? (
          <CodeEditor
            value={q.data}
            onChange={() => {}}
            language="plaintext"
            disabled
            height={480}
            className="text-xs"
          />
        ) : null}
      </PreviewDialogQueryBody>
    </PreviewDialogLayout>
  )
}
