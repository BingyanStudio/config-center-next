"use client"

import { useMemo, useState } from "react"

import { DataTable, type DataTableColumnDef } from "~/components/ui/data-table"
import { Button } from "~/components/ui/button"
import { ActionTooltip } from "~/components/ui/tooltip"
import { DropdownMenuItem } from "~/components/ui/dropdown-menu"
import { TableRowActions } from "~/components/ui/table-row-actions"
import { SchemaPreviewDialog } from "~/components/dialog/dialogs/readonly/schema-preview-dialog"
import { formatConfigCell } from "~/lib/format/text"
import { cn } from "~/lib/utils"
import type { ApplicationConfig } from "~/types/config"

export interface ConfigItemsDataTableProps {
  className?: string
  appName?: string
  data: ApplicationConfig[]
  onEdit?: (config: ApplicationConfig) => void
  onDelete?: (config: ApplicationConfig) => void
  emptyMessage?: string
  showCaption?: boolean
  isLoading?: boolean
}

export function ConfigItemsDataTable({
  className,
  appName,
  data,
  onEdit,
  onDelete,
  emptyMessage = "暂无配置项",
  showCaption = true,
  isLoading = false,
}: ConfigItemsDataTableProps) {
  const [previewSchemaName, setPreviewSchemaName] = useState<string | null>(
    null
  )
  const [previewSchemaOpen, setPreviewSchemaOpen] = useState(false)

  const columns = useMemo<DataTableColumnDef<ApplicationConfig>[]>(
    () => [
      {
        accessorKey: "name",
        header: () => <span className="inline-block min-w-40">名称</span>,
        cell: ({ row }) => (
          <span className="inline-block max-w-64 min-w-40 text-sm font-medium wrap-break-word whitespace-normal">
            {row.original.name}
          </span>
        ),
      },
      {
        accessorKey: "type",
        header: () => <span className="inline-block min-w-24">类型</span>,
        cell: ({ row }) => (
          <span className="inline-block min-w-24 text-sm">
            {row.original.type}
          </span>
        ),
      },
      {
        accessorKey: "schema_name",
        header: () => <span className="inline-block min-w-32">Schema</span>,
        cell: ({ row }) => {
          const sn = row.original.schema_name || row.original.schema_id
          if (!sn) {
            return (
              <span className="inline-block max-w-56 min-w-32 text-sm wrap-break-word whitespace-normal text-muted-foreground">
                —
              </span>
            )
          }
          if (appName) {
            return (
              <ActionTooltip content="查看 Schema">
                <Button
                  type="button"
                  variant="link"
                  className="max-w-56 min-w-32 justify-start px-0 text-left text-sm wrap-break-word whitespace-normal text-primary underline-offset-4 hover:underline"
                  onClick={() => {
                    setPreviewSchemaName(String(sn))
                    setPreviewSchemaOpen(true)
                  }}
                >
                  {sn}
                </Button>
              </ActionTooltip>
            )
          }
          return (
            <span className="inline-block max-w-56 min-w-32 text-sm wrap-break-word whitespace-normal text-muted-foreground">
              {sn}
            </span>
          )
        },
      },
      {
        accessorKey: "comment",
        header: () => <span className="inline-block min-w-40">备注</span>,
        cell: ({ row }) => (
          <span className="inline-block max-w-80 min-w-40 text-sm wrap-break-word whitespace-normal text-muted-foreground">
            {row.original.comment || "—"}
          </span>
        ),
      },
      {
        id: "value",
        header: () => <span className="inline-block min-w-md">值</span>,
        cell: ({ row }) => {
          const v = row.original.value
          return (
            <pre className="max-h-100 max-w-208 min-w-md overflow-auto rounded-md bg-muted/50 p-2 text-sm wrap-break-word break-all whitespace-pre-wrap">
              {formatConfigCell(v, v)}
            </pre>
          )
        },
      },
      {
        id: "actions",
        header: () => <span className="block min-w-20 text-center">操作</span>,
        cell: ({ row }) => {
          const cfg = row.original
          return (
            <div className="min-w-20">
              <TableRowActions title={`配置：${cfg.name}`} label="配置项">
                <DropdownMenuItem
                  disabled={!onEdit}
                  onClick={() => onEdit?.(cfg)}
                >
                  编辑配置
                </DropdownMenuItem>
                <DropdownMenuItem
                  variant="destructive"
                  disabled={!onDelete}
                  onClick={() => onDelete?.(cfg)}
                >
                  删除配置
                </DropdownMenuItem>
              </TableRowActions>
            </div>
          )
        },
      },
    ],
    [onEdit, onDelete]
  )

  const caption = showCaption ? "配置项" : undefined

  return (
    <>
      <DataTable
        className={cn("min-w-280", className)}
        columns={columns}
        data={data}
        isLoading={isLoading}
        loadingLabel="正在加载配置项"
        caption={caption}
        emptyRowContent={emptyMessage}
      />
      {appName && previewSchemaName ? (
        <SchemaPreviewDialog
          appName={appName}
          schemaName={previewSchemaName}
          open={previewSchemaOpen}
          onOpenChange={setPreviewSchemaOpen}
        />
      ) : null}
    </>
  )
}
