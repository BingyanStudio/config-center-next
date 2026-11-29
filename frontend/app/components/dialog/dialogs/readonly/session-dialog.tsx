import { useRef, useState } from "react"

import { Button } from "~/components/ui/button"
import { TableFrame } from "~/components/layouts/app-page"
import { Table, TableBody, TableCell, TableRow } from "~/components/ui/table"
import { getNicknameFromToken, getTokenExpiresAt } from "~/lib/auth/token"
import {
  clearSessionRefreshRequest,
  requestSessionRefresh,
  setAuthReturnPath,
} from "~/lib/auth/return-path"
import { getUserManager } from "~/lib/auth/oidc"
import { formatApiErrorMessage } from "~/lib/errors/api"
import { Spinner } from "~/components/ui/spinner"
import { useAuthStore } from "~/store"
import {
  FormDialogContent,
  ResponsiveFormRoot,
} from "~/components/dialog/layout"

export function SessionDialog({
  open,
  onOpenChange,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const nickname = useAuthStore((s) => getNicknameFromToken(s.adminToken))
  const expiresAt = useAuthStore((s) => getTokenExpiresAt(s.adminToken))
  const busy = useRef(false)
  const [refreshing, setRefreshing] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function refreshSession() {
    if (busy.current) return
    busy.current = true
    setRefreshing(true)
    setError(null)
    try {
      requestSessionRefresh()
      setAuthReturnPath(
        `${window.location.pathname}${window.location.search}${window.location.hash}`
      )
      await (await getUserManager()).signinRedirect()
    } catch (err) {
      clearSessionRefreshRequest()
      setError(formatApiErrorMessage(err, "无法刷新会话，请重试"))
      busy.current = false
      setRefreshing(false)
    }
  }

  return (
    <ResponsiveFormRoot open={open} onOpenChange={onOpenChange}>
      <FormDialogContent title="会话状态">
        <div className="flex flex-col gap-4">
          <TableFrame>
            <Table>
              <TableBody>
                <TableRow>
                  <TableCell className="font-medium">登录用户</TableCell>
                  <TableCell className="wrap-anywhere whitespace-normal">
                    {nickname ?? "用户"}
                  </TableCell>
                </TableRow>
                <TableRow>
                  <TableCell className="font-medium">会话过期时间</TableCell>
                  <TableCell className="whitespace-normal tabular-nums">
                    {expiresAt !== null ? (
                      <time dateTime={new Date(expiresAt).toISOString()}>
                        {new Date(expiresAt).toLocaleString("zh-CN", {
                          hour12: false,
                        })}
                      </time>
                    ) : (
                      "未提供过期时间"
                    )}
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </TableFrame>
          {error ? (
            <p role="alert" className="text-sm text-destructive">
              {error}
            </p>
          ) : null}
          <Button
            className="w-full"
            disabled={refreshing}
            onClick={refreshSession}
          >
            {refreshing ? <Spinner data-icon="inline-start" /> : null}
            {refreshing ? "正在刷新…" : "刷新会话"}
          </Button>
        </div>
      </FormDialogContent>
    </ResponsiveFormRoot>
  )
}
