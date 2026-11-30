import { useState } from "react"
import { useNavigate } from "react-router"

import { AppDialog } from "~/components/dialog"
import { SessionDialog } from "~/components/dialog/dialogs/readonly/session-dialog"
import { Button } from "~/components/ui/button"
import { ActionTooltip } from "~/components/ui/tooltip"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu"
import { getNicknameFromToken } from "~/lib/auth/token"
import { closeSidebarIfMobile, useAuthStore } from "~/store"

export function SidebarAccount() {
  const nickname =
    useAuthStore((s) => getNicknameFromToken(s.adminToken)) ?? "用户"
  const navigate = useNavigate()
  const [createOpen, setCreateOpen] = useState(false)
  const [sessionOpen, setSessionOpen] = useState(false)
  const initial = Array.from(nickname)[0]?.toUpperCase() ?? "用"

  function go(path: string) {
    navigate(path)
    closeSidebarIfMobile()
  }

  return (
    <>
      <AppDialog
        type="create"
        trigger={null}
        open={createOpen}
        onOpenChange={setCreateOpen}
      />
      <SessionDialog open={sessionOpen} onOpenChange={setSessionOpen} />
      <DropdownMenu>
        <ActionTooltip content="账户与会话" side="right">
          <DropdownMenuTrigger
            render={
              <Button
                variant="ghost"
                aria-label={`${nickname} · 账户与会话`}
                className="h-7.5 w-full justify-start gap-2 px-1.5"
              />
            }
          >
            <span
              aria-hidden="true"
              className="flex size-5 shrink-0 items-center justify-center rounded-sm bg-muted text-xs font-medium text-foreground"
            >
              {initial}
            </span>
            <span className="min-w-0 truncate text-left">{nickname}</span>
          </DropdownMenuTrigger>
        </ActionTooltip>
        <DropdownMenuContent side="top" align="start" sideOffset={10}>
          <div className="flex min-w-0 items-center gap-2 px-2 py-1">
            <span
              aria-hidden="true"
              className="flex size-6 shrink-0 items-center justify-center rounded-sm bg-muted text-xs font-medium text-foreground"
            >
              {initial}
            </span>
            <div className="min-w-0">
              <p className="truncate text-sm font-medium text-foreground">
                {nickname}
              </p>
            </div>
          </div>
          <DropdownMenuSeparator />
          <DropdownMenuGroup>
            <DropdownMenuItem onClick={() => setSessionOpen(true)}>
              会话状态
            </DropdownMenuItem>
            <DropdownMenuItem onClick={() => go("/keys")}>
              MCP 管理
            </DropdownMenuItem>
          </DropdownMenuGroup>
          <DropdownMenuSeparator />
          <DropdownMenuGroup>
            <DropdownMenuItem onClick={() => setCreateOpen(true)}>
              创建新应用
            </DropdownMenuItem>
          </DropdownMenuGroup>
        </DropdownMenuContent>
      </DropdownMenu>
    </>
  )
}
