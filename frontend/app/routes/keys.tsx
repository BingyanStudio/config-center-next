import { useEffect, useRef, useState } from "react"
import { type MetaFunction } from "react-router"
import { useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import { ConfirmDialog } from "~/components/dialog/confirm-dialog"
import { CreateApiKeyDialog } from "~/components/dialog/dialogs/form/create-api-key-dialog"
import { TableFrame } from "~/components/layouts"
import { Button } from "~/components/ui/button"
import { ActionTooltip } from "~/components/ui/tooltip"
import { TableLoadingRows } from "~/components/ui/data-table"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "~/components/ui/table"
import { ValueSkeleton } from "~/components/ui/value-skeleton"
import {
  userApiKeyQueryKey,
  useUserApiKeysQuery,
} from "~/hooks/use-user-api-keys"
import { deleteUserApiKey } from "~/lib/api/user-api-keys"
import { formatApiErrorMessage, isNotFoundError } from "~/lib/errors/api"
import type { UserApiKey } from "~/types/user-api-key"
import { getMcpUrl, MCP_PATH } from "~/lib/api/mcp-url"
import { useMcpUiStore } from "~/store/mcp-ui-store"
import { pageTitle } from "@config"

export const meta: MetaFunction = () => [{ title: pageTitle("MCP 管理") }]

export default function KeysPage() {
  const qc = useQueryClient()
  const keys = useUserApiKeysQuery()
  const busy = useRef(false)
  const creating = useMcpUiStore((s) => s.creatingKey)
  const setCreating = useMcpUiStore((s) => s.setCreatingKey)
  const pending = useMcpUiStore((s) => s.deletingKey)
  const setPending = useMcpUiStore((s) => s.setDeletingKey)
  const [deleteTarget, setDeleteTarget] = useState<UserApiKey | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [mcpUrl, setMcpUrl] = useState(MCP_PATH)

  useEffect(() => {
    setMcpUrl(getMcpUrl(window.location.origin))
    return () => {
      setCreating(false)
    }
  }, [setCreating])

  async function copyMcpUrl() {
    try {
      await navigator.clipboard.writeText(getMcpUrl(window.location.origin))
      toast.success("MCP 地址已复制")
    } catch {
      toast.error("复制失败，请手动复制地址")
    }
  }

  async function remove() {
    if (!deleteTarget || busy.current) return false
    busy.current = true
    setPending(true)
    setDeleteError(null)
    try {
      await deleteUserApiKey(deleteTarget.id)
      toast.success("API Key 已删除")
    } catch (err) {
      if (!isNotFoundError(err)) {
        setDeleteError(formatApiErrorMessage(err, "删除失败"))
        return false
      }
      toast.info("这条 API Key 已不存在，列表已更新")
    } finally {
      busy.current = false
      setPending(false)
    }
    await qc.cancelQueries({ queryKey: userApiKeyQueryKey })
    qc.setQueryData<UserApiKey[]>(userApiKeyQueryKey, (previous) =>
      previous?.filter((key) => key.id !== deleteTarget.id)
    )
    setDeleteTarget(null)
    void qc.invalidateQueries({ queryKey: userApiKeyQueryKey })
  }

  return (
    <div className="mx-auto max-w-2xl px-4">
      <header className="my-4 flex flex-col items-start gap-1">
        <span className="text-sm text-muted-foreground">MCP</span>
        <h1 className="text-2xl font-medium tracking-tight">MCP 管理</h1>
      </header>
      <section
        className="my-4 flex min-w-0 flex-col gap-2"
        aria-label="MCP 服务地址"
      >
        <span className="text-sm font-medium">MCP URL</span>
        <TableFrame>
          <Table>
            <TableBody>
              <TableRow>
                <TableCell className="wrap-all w-full font-mono whitespace-normal">
                  {mcpUrl}
                </TableCell>
                <TableCell className="text-right">
                  <ActionTooltip content="复制 MCP 地址">
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => void copyMcpUrl()}
                    >
                      复制
                    </Button>
                  </ActionTooltip>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </TableFrame>
      </section>
      <h2 className="my-4 text-sm font-medium">API Key 管理</h2>
      <TableFrame>
        <Table className="table-fixed" aria-label="API Key 统计">
          <TableHeader>
            <TableRow>
              <TableHead className="font-medium">统计</TableHead>
              <TableHead className="text-center font-medium">值</TableHead>
              <TableHead className="w-24 text-center font-medium">
                操作
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow>
              <TableCell className="font-medium">已有凭证</TableCell>
              <TableCell className="text-center">
                {keys.isPending ? (
                  <ValueSkeleton width="2rem" />
                ) : (
                  (keys.data?.length ?? "—")
                )}
              </TableCell>
              <TableCell className="text-center">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={keys.isFetching || pending}
                  onClick={() => void keys.refetch()}
                >
                  {keys.isFetching ? "刷新中…" : "刷新"}
                </Button>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </TableFrame>
      <section
        aria-label="已有 API Key"
        className="my-4 flex min-w-0 flex-col gap-2"
      >
        <TableFrame>
          <Table className="table-fixed" aria-busy={keys.isPending}>
            <TableHeader>
              <TableRow>
                <TableHead className="font-medium">名称</TableHead>
                <TableHead className="w-24 text-center font-medium">
                  操作
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {keys.isPending ? (
                <TableLoadingRows columns={2} label="正在加载 API Key" />
              ) : keys.isError ? (
                <TableRow>
                  <TableCell
                    colSpan={2}
                    className="whitespace-normal text-destructive"
                  >
                    <p role="alert">
                      {formatApiErrorMessage(keys.error, "加载 API Key 失败")}
                      ，请尝试刷新。
                    </p>
                  </TableCell>
                </TableRow>
              ) : null}
              {keys.data?.length === 0 ? (
                <TableRow>
                  <TableCell
                    colSpan={2}
                    className="py-6 text-center text-muted-foreground"
                  >
                    暂无 API Key
                  </TableCell>
                </TableRow>
              ) : null}
              {keys.data?.map((key) => (
                <TableRow key={key.id}>
                  <TableCell className="whitespace-normal">
                    <div className="flex min-w-0 flex-col gap-1">
                      <p className="font-medium wrap-break-word">{key.name}</p>
                      <p className="text-xs text-muted-foreground">
                        <span className="font-mono">#{key.id}</span> / 创建于{" "}
                        {new Date(key.created_at).toLocaleString("zh-CN", {
                          hour12: false,
                        })}
                      </p>
                    </div>
                  </TableCell>
                  <TableCell className="text-center">
                    <Button
                      variant="destructive"
                      size="sm"
                      disabled={pending}
                      aria-label={`删除 ${key.name}（ID ${key.id}）`}
                      onClick={() => {
                        setDeleteTarget(key)
                        setDeleteError(null)
                      }}
                    >
                      删除
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableFrame>
        <Button
          className="w-full"
          disabled={pending}
          onClick={() => setCreating(true)}
        >
          新增 API Key
        </Button>
      </section>

      <CreateApiKeyDialog open={creating} onOpenChange={setCreating} />
      <ConfirmDialog
        open={deleteTarget !== null}
        onOpenChange={(open) => {
          if (!open && !busy.current) setDeleteTarget(null)
        }}
        title="删除这条 API Key？"
        confirmLabel="确认删除"
        isPending={pending}
        onConfirm={remove}
        description={
          <>
            <span>
              「{deleteTarget?.name}」（#{deleteTarget?.id}
              ）的新请求立即失效，无法撤销。
            </span>
            {deleteError ? (
              <span role="alert" className="mt-2 block text-destructive">
                {deleteError}
              </span>
            ) : null}
          </>
        }
      />
    </div>
  )
}
