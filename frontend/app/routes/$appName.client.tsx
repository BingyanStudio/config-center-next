"use client"

import { useCallback, useMemo, useState } from "react"
import { useParams, type MetaFunction } from "react-router"
import { Eye } from "lucide-react"

import {
  ClientConfigDetailDialog,
  ClientConfigRawDialog,
} from "~/components/dialog"
import { PageRoot, PageBar, TableFrame } from "~/components/layouts"
import { Button } from "~/components/ui/button"
import { DropdownMenuItem } from "~/components/ui/dropdown-menu"
import { DataTable, type DataTableColumnDef } from "~/components/ui/data-table"
import { Spinner } from "~/components/ui/spinner"
import { TableRowActions } from "~/components/ui/table-row-actions"
import { useApplicationQuery } from "~/hooks/use-applications"
import { useClientConfigsQuery } from "~/hooks/use-client-configs"
import { formatConfigCell } from "~/lib/format/format-config-cell"
import { previewLongText } from "~/lib/format/preview-long-text"
import { throwIfQueryError } from "~/lib/errors/query"
import type { ApplicationConfig } from "~/types/config"
import { pageTitle } from "@config"

export const meta: MetaFunction = ({ params }) => {
  const name = params.appName ?? ""
  return [{ title: name ? pageTitle(name, "客户端配置") : pageTitle() }]
}

export default function AppClientConfigsPage() {
  const { appName } = useParams<{ appName: string }>()

  const {
    data: appDetail,
    isPending: appPending,
    isError: appIsError,
    error: appErr,
  } = useApplicationQuery(appName, { enabled: Boolean(appName) })

  const {
    data: configs,
    isPending: listPending,
    isError: listError,
    error: listErr,
  } = useClientConfigsQuery(appName, { enabled: Boolean(appName) })

  const [detailName, setDetailName] = useState<string | null>(null)
  const [rawName, setRawName] = useState<string | null>(null)

  const displayName = appDetail?.name ?? appName ?? "—"

  const openDetail = useCallback((c: ApplicationConfig) => {
    setDetailName(c.name)
  }, [])

  const openRaw = useCallback((c: ApplicationConfig) => {
    setRawName(c.name)
  }, [])

  const columns = useMemo<DataTableColumnDef<ApplicationConfig>[]>(
    () => [
      {
        accessorKey: "name",
        header: () => <span className="inline-block min-w-32">名称</span>,
        cell: ({ row }) => (
          <span className="inline-block min-w-32 font-medium wrap-break-word">
            {row.original.name}
          </span>
        ),
      },
      {
        accessorKey: "type",
        header: () => <span className="inline-block min-w-20">类型</span>,
        cell: ({ row }) => (
          <span className="inline-block min-w-20 text-muted-foreground">
            {row.original.type}
          </span>
        ),
      },
      {
        accessorKey: "schema_name",
        header: () => <span className="inline-block min-w-32">Schema</span>,
        cell: ({ row }) => (
          <span className="inline-block min-w-32 wrap-break-word text-muted-foreground">
            {row.original.schema_name || row.original.schema_id || "—"}
          </span>
        ),
      },
      {
        accessorKey: "comment",
        header: () => <span className="inline-block min-w-32">备注</span>,
        cell: ({ row }) => (
          <span className="inline-block min-w-32 wrap-break-word text-muted-foreground">
            {row.original.comment || "—"}
          </span>
        ),
      },
      {
        id: "value-preview",
        header: () => <span className="inline-block min-w-96">值预览</span>,
        cell: ({ row }) => (
          <div className="max-w-full min-w-0 overflow-hidden">
            <pre className="max-h-32 max-w-full overflow-auto rounded-md bg-muted/40 p-2 font-mono text-sm wrap-break-word break-all whitespace-pre-wrap text-muted-foreground">
              {previewLongText(
                formatConfigCell(row.original.value, row.original.value ?? ""),
                800
              )}
            </pre>
          </div>
        ),
      },
      {
        id: "actions",
        header: () => <span className="block min-w-20 text-center">操作</span>,
        cell: ({ row }) => (
          <TableRowActions
            title={`配置：${row.original.name}`}
            label="Client API"
          >
            <DropdownMenuItem onClick={() => openDetail(row.original)}>
              结构化详情
            </DropdownMenuItem>
            <DropdownMenuItem onClick={() => openRaw(row.original)}>
              Raw 字符串
            </DropdownMenuItem>
          </TableRowActions>
        ),
      },
    ],
    [openDetail, openRaw]
  )

  throwIfQueryError(appIsError, appErr)
  throwIfQueryError(listError, listErr)

  return (
    <PageRoot>
      <PageBar
        left={
          <>
            {appPending ? <Spinner className="size-4 shrink-0" /> : null}
            <div className="flex min-w-0 flex-col gap-0.5">
              <h1 className="text-base font-medium">
                {displayName}
                <span className="font-normal text-muted-foreground">
                  {" "}
                  / 客户端配置
                </span>
              </h1>
            </div>
          </>
        }
        right={
          <Button type="button" disabled variant="ghost">
            <Eye className="size-4" />
          </Button>
        }
      />

      <TableFrame>
        <DataTable
          className="min-w-[960px] table-fixed"
          columns={columns}
          data={configs ?? []}
          isLoading={listPending}
          loadingLabel="正在加载客户端配置"
          emptyRowContent="暂无数据"
        />
      </TableFrame>

      <ClientConfigDetailDialog
        appName={appName ?? ""}
        configName={detailName}
        open={detailName !== null}
        onOpenChange={(o) => {
          if (!o) setDetailName(null)
        }}
      />
      <ClientConfigRawDialog
        appName={appName ?? ""}
        configName={rawName}
        open={rawName !== null}
        onOpenChange={(o) => {
          if (!o) setRawName(null)
        }}
      />
    </PageRoot>
  )
}
