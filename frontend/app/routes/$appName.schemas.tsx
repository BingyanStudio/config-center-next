"use client"

import { useCallback, useMemo, useState } from "react"
import { useParams, type MetaFunction } from "react-router"
import { Plus } from "lucide-react"
import { toast } from "sonner"

import { ConfirmDialog } from "~/components/dialog/confirm-dialog"
import { SchemaItemDialog } from "~/components/dialog/dialogs/form/schema-item-dialog"
import { PageRoot, PageBar, TableFrame } from "~/components/layouts"
import { Button } from "~/components/ui/button"
import { ActionTooltip } from "~/components/ui/tooltip"
import { DropdownMenuItem } from "~/components/ui/dropdown-menu"
import { DataTable, type DataTableColumnDef } from "~/components/ui/data-table"
import { Spinner } from "~/components/ui/spinner"
import { TableRowActions } from "~/components/ui/table-row-actions"
import { useApplicationQuery } from "~/hooks/use-applications"
import { useDeleteSchemaMutation, useSchemasQuery } from "~/hooks/use-schemas"
import { formatApiErrorMessage } from "~/lib/errors/api"
import { previewLongText } from "~/lib/format/text"
import type { ApplicationSchema } from "~/types/schema"
import dayjs from "dayjs"
import { pageTitle } from "@config"

export const meta: MetaFunction = ({ params }) => {
  const name = params.appName ?? ""
  return [{ title: name ? pageTitle(name, "Schema") : pageTitle() }]
}

export default function AppSchemasPage() {
  const { appName } = useParams<{ appName: string }>()

  const {
    data: appDetail,
    isPending: appPending,
    isError: appIsError,
    error: appErr,
  } = useApplicationQuery(appName, { enabled: Boolean(appName) })

  const {
    data: schemas,
    isPending: listPending,
    isError: listError,
    error: listErr,
  } = useSchemasQuery(appName, {
    enabled: Boolean(appName),
    listParams: { order: "-updated_at" },
  })

  const [createOpen, setCreateOpen] = useState(false)
  const [editName, setEditName] = useState<string | null>(null)
  const [editOpen, setEditOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<ApplicationSchema | null>(
    null
  )

  const deleteMutation = useDeleteSchemaMutation({
    onSuccess: () => {
      toast.success("Schema 已删除")
      setDeleteTarget(null)
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "删除失败")),
  })

  const handleEdit = useCallback((s: ApplicationSchema) => {
    setEditName(s.name)
    setEditOpen(true)
  }, [])

  const displayName = appDetail?.name ?? appName ?? "—"

  const columns = useMemo<DataTableColumnDef<ApplicationSchema>[]>(
    () => [
      {
        accessorKey: "name",
        header: () => <span className="inline-block min-w-36">名称</span>,
        cell: ({ row }) => (
          <span className="inline-block min-w-36 font-medium wrap-break-word">
            {row.original.name}
          </span>
        ),
      },
      {
        id: "value",
        header: () => <span className="inline-block min-w-96">内容预览</span>,
        cell: ({ row }) => (
          <div className="max-w-full min-w-0 overflow-hidden">
            <pre className="max-h-32 max-w-full overflow-auto rounded-md bg-muted/50 p-2 text-sm wrap-break-word break-all whitespace-pre-wrap">
              {previewLongText(row.original.value, 120)}
            </pre>
          </div>
        ),
      },
      {
        accessorKey: "comment",
        header: () => <span className="inline-block min-w-36">备注</span>,
        cell: ({ row }) => (
          <span className="inline-block min-w-36 wrap-break-word text-muted-foreground">
            {row.original.comment || "—"}
          </span>
        ),
      },
      {
        accessorKey: "updated_at",
        header: () => <span className="inline-block min-w-28">更新时间</span>,
        cell: ({ row }) => (
          <span className="inline-block min-w-28 whitespace-nowrap text-muted-foreground">
            {row.original.updated_at
              ? dayjs(row.original.updated_at).format("MM/DD HH:mm")
              : "—"}
          </span>
        ),
      },
      {
        id: "actions",
        header: () => <span className="block min-w-20 text-center">操作</span>,
        cell: ({ row }) => (
          <TableRowActions
            title={`Schema：${row.original.name}`}
            label="Schema"
          >
            <DropdownMenuItem onClick={() => handleEdit(row.original)}>
              编辑
            </DropdownMenuItem>
            <DropdownMenuItem
              variant="destructive"
              onClick={() => setDeleteTarget(row.original)}
            >
              删除
            </DropdownMenuItem>
          </TableRowActions>
        ),
      },
    ],
    [handleEdit]
  )

  return (
    <PageRoot>
      <PageBar
        left={
          <>
            {appPending ? <Spinner className="size-4 shrink-0" /> : null}
            <h1 className="text-base font-medium">
              {displayName}
              <span className="font-normal text-muted-foreground">
                {" "}
                / Schema
              </span>
            </h1>
          </>
        }
        right={
          <>
            <ActionTooltip
              content={appName ? "新增 Schema" : "应用未加载"}
            >
              <Button
                type="button"
                variant="secondary"
                size="icon"
                disabled={!appName}
                focusableWhenDisabled={!appName}
                aria-label="新增 Schema"
                onClick={() => setCreateOpen(true)}
              >
                <Plus />
              </Button>
            </ActionTooltip>
          </>
        }
      />

      <TableFrame>
        <DataTable
          className="min-w-[800px] table-fixed"
          columns={columns}
          data={schemas ?? []}
          isLoading={listPending}
          loadingLabel="正在加载 Schema"
          emptyRowContent="暂无 Schema 数据"
        />
      </TableFrame>

      <SchemaItemDialog
        mode="create"
        appName={appName ?? ""}
        open={createOpen}
        onOpenChange={setCreateOpen}
      />
      {editName ? (
        <SchemaItemDialog
          key={editName}
          mode="edit"
          appName={appName ?? ""}
          schemaName={editName}
          open={editOpen}
          onOpenChange={setEditOpen}
        />
      ) : null}
      <ConfirmDialog
        open={deleteTarget !== null}
        onOpenChange={(o) => {
          if (!o) setDeleteTarget(null)
        }}
        title="删除 Schema？"
        description={
          deleteTarget
            ? `删除「${deleteTarget.name}」可能影响关联配置，且无法撤销。`
            : undefined
        }
        confirmLabel="删除"
        isPending={deleteMutation.isPending}
        onConfirm={() => {
          if (!deleteTarget || !appName) return Promise.resolve()
          return deleteMutation.mutateAsync({
            appName,
            schemaName: deleteTarget.name,
          })
        }}
      />
    </PageRoot>
  )
}
