"use client"

import { useState, type ReactNode } from "react"
import { useNavigate, useParams } from "react-router"
import { Ellipsis, EllipsisVertical, Eye, Power, Wrench } from "lucide-react"
import { toast } from "sonner"

import AppDialog from "~/components/dialog/dialogs/form/app-dialog"
import { ConfirmDialog } from "~/components/dialog/confirm-dialog"
import { VersionDialog } from "~/components/dialog/dialogs/form/version-dialog"
import { Button } from "~/components/ui/button"
import { ActionTooltip } from "~/components/ui/tooltip"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu"
import {
  useDeleteApplicationMutation,
  useRestartApplicationMutation,
  useUpdateApplicationMutation,
} from "~/hooks/use-applications"
import { useDeleteVersionMutation } from "~/hooks/use-versions"
import { formatApiErrorMessage } from "~/lib/errors/api"
import { closeSidebarIfMobile } from "~/store"
import { cn } from "~/lib/utils"
import type { ApplicationVersion } from "~/types/version"

function OptionalSubmenu({
  enabled,
  label,
  children,
}: {
  enabled: boolean
  label: string
  children: ReactNode
}) {
  if (!enabled) return <>{children}</>
  return (
    <DropdownMenuGroup>
      <DropdownMenuSub>
        <DropdownMenuSubTrigger>{label}</DropdownMenuSubTrigger>
        <DropdownMenuSubContent className="w-48! max-w-[calc(100vw-1rem)] min-w-0!">
          {children}
        </DropdownMenuSubContent>
      </DropdownMenuSub>
    </DropdownMenuGroup>
  )
}

export interface AppActionsDropdownProps {
  appName: string
  currentVersion: string
  productionVersionName: string
  versions: ApplicationVersion[]
  k8sNamespace?: string
  k8sDeployment?: string
  variant?: "page" | "sidebar" | "topbar"
  updatedAt?: string
  activeRouteAppName?: string
  showVersionOverview?: boolean
  sidebarRowSelected?: boolean
  onVersionChange?: (version: string) => void
  className?: string
}

export function AppActionsDropdown({
  appName,
  currentVersion,
  productionVersionName,
  versions,
  k8sNamespace,
  k8sDeployment,
  variant = "page",
  sidebarRowSelected = false,
  onVersionChange,
  className,
  updatedAt,
  activeRouteAppName,
  showVersionOverview = false,
}: AppActionsDropdownProps) {
  const navigate = useNavigate()
  const routeAppName =
    useParams<{ appName?: string }>().appName ?? activeRouteAppName
  const [editOpen, setEditOpen] = useState(false)
  const [deleteAppOpen, setDeleteAppOpen] = useState(false)
  const [createVersionOpen, setCreateVersionOpen] = useState(false)
  const [editVersionOpen, setEditVersionOpen] = useState(false)
  const [deleteVersionOpen, setDeleteVersionOpen] = useState(false)
  const [publishConfirmOpen, setPublishConfirmOpen] = useState(false)
  const [restartConfirmOpen, setRestartConfirmOpen] = useState(false)

  const publishProductionMutation = useUpdateApplicationMutation({
    onSuccess: () => {
      toast.success("已发布为生产版本")
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "发布失败")),
  })

  const restartAppMutation = useRestartApplicationMutation({
    onSuccess: () => {
      toast.success("应用重启中")
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "重启失败")),
  })

  const deleteAppMutation = useDeleteApplicationMutation({
    onSuccess: () => {
      toast.success("应用已删除")
      if (routeAppName === appName) {
        navigate("/")
        if (variant === "sidebar") closeSidebarIfMobile()
      }
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "删除失败")),
  })

  const deleteVersionMutation = useDeleteVersionMutation({
    onSuccess: (_, vars) => {
      toast.success("版本已删除")
      const remaining = versions.filter((v) => v.name !== vars.versionName)
      const next = remaining[0]?.name
      if (next) {
        navigate(`/${encodeURIComponent(appName)}/${encodeURIComponent(next)}`)
      } else {
        navigate("/")
      }
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "删除版本失败")),
  })

  function handleVersionChange(v: string) {
    if (onVersionChange) onVersionChange(v)
    else navigate(`/${encodeURIComponent(appName)}/${encodeURIComponent(v)}`)
    if (variant === "topbar") closeSidebarIfMobile()
  }

  async function copyPageLink() {
    try {
      await navigator.clipboard.writeText(window.location.href)
      toast.success("页面链接已复制")
    } catch {
      toast.error("复制失败，请手动复制地址")
    }
  }

  const canDeleteVersion = versions.length > 1
  const isCurrentProduction =
    productionVersionName !== "" && currentVersion === productionVersionName
  const canRestart =
    Boolean(k8sNamespace?.trim()) && Boolean(k8sDeployment?.trim())

  return (
    <>
      <AppDialog
        type="edit"
        appName={appName}
        trigger={null}
        open={editOpen}
        onOpenChange={setEditOpen}
      />
      <ConfirmDialog
        open={deleteAppOpen}
        onOpenChange={setDeleteAppOpen}
        title="删除应用？"
        description={`删除「${appName}」后无法撤销。`}
        confirmLabel="删除"
        isPending={deleteAppMutation.isPending}
        onConfirm={() => deleteAppMutation.mutateAsync(appName)}
      />
      <ConfirmDialog
        open={deleteVersionOpen}
        onOpenChange={setDeleteVersionOpen}
        title="删除版本？"
        description={`删除「${currentVersion}」后无法撤销。`}
        confirmLabel="删除"
        isPending={deleteVersionMutation.isPending}
        onConfirm={() =>
          deleteVersionMutation.mutateAsync({
            appName,
            versionName: currentVersion,
          })
        }
      />
      <ConfirmDialog
        open={publishConfirmOpen}
        onOpenChange={setPublishConfirmOpen}
        intent="primary"
        title="发布为生产版本？"
        description={
          <>
            将「{currentVersion}」设为「{appName}」的生产版本。
          </>
        }
        confirmLabel="确认发布"
        isPending={publishProductionMutation.isPending}
        onConfirm={() =>
          publishProductionMutation.mutateAsync({
            appName,
            body: {
              current_version_id: versions.find(
                (v) => v.name === currentVersion
              )?.id,
            },
          })
        }
      />
      <ConfirmDialog
        open={restartConfirmOpen}
        onOpenChange={setRestartConfirmOpen}
        intent="primary"
        mediaIcon={<Power className="size-6" />}
        title="重启应用？"
        description={
          <>
            将重启「{appName}」对应的 Deployment。
            {k8sNamespace?.trim() && k8sDeployment?.trim() ? (
              <div className="mt-2 rounded-md bg-muted px-2 py-1 text-muted-foreground">
                <span className="">
                  <span className="font-medium">命名空间：</span>
                  {k8sNamespace.trim()}
                  <br />
                  <span className="font-medium">Deployment：</span>
                  {k8sDeployment.trim()}
                </span>
              </div>
            ) : null}
          </>
        }
        confirmLabel="确认重启"
        isPending={restartAppMutation.isPending}
        onConfirm={() => restartAppMutation.mutateAsync(appName)}
      />
      <VersionDialog
        mode="create"
        appName={appName}
        parentVersions={versions}
        open={createVersionOpen}
        onOpenChange={setCreateVersionOpen}
      />
      <VersionDialog
        mode="edit"
        appName={appName}
        versionName={currentVersion}
        open={editVersionOpen}
        onOpenChange={setEditVersionOpen}
      />
      <DropdownMenu>
        <ActionTooltip
          content="更多操作"
          side={
            variant === "sidebar"
              ? "right"
              : variant === "topbar"
                ? "bottom"
                : "top"
          }
        >
          <DropdownMenuTrigger
            render={
              <Button
                variant={variant === "page" ? "secondary" : "ghost"}
                size={variant === "sidebar" ? "icon-sm" : "icon"}
                className={cn(
                  "shrink-0",
                  variant === "sidebar" &&
                    (sidebarRowSelected
                      ? "text-primary hover:bg-primary/10 focus-visible:bg-primary/10 aria-expanded:bg-primary/15"
                      : "text-muted-foreground hover:bg-muted hover:text-foreground aria-expanded:bg-muted"),
                  className
                )}
                aria-label="应用与版本操作"
              />
            }
          >
            {variant === "sidebar" ? (
              <EllipsisVertical className="size-5" />
            ) : variant === "topbar" ? (
              <Ellipsis size={24} />
            ) : (
              <Wrench size={24} />
            )}
          </DropdownMenuTrigger>
        </ActionTooltip>
        <DropdownMenuContent
          align={variant === "sidebar" ? "start" : "end"}
          sideOffset={variant === "topbar" ? 8 : 4}
          className={
            variant === "topbar"
              ? "w-48! max-w-[calc(100vw-1rem)] min-w-0!"
              : "min-w-36"
          }
        >
          {variant === "topbar" ? (
            <>
              <DropdownMenuGroup>
                <DropdownMenuItem onClick={() => void copyPageLink()}>
                  复制页面链接
                </DropdownMenuItem>
              </DropdownMenuGroup>
              <DropdownMenuSeparator />
            </>
          ) : null}
          <OptionalSubmenu enabled={variant === "topbar"} label="应用管理">
            <DropdownMenuGroup>
              <DropdownMenuLabel className="sr-only">应用</DropdownMenuLabel>
              <DropdownMenuItem onClick={() => setEditOpen(true)}>
                编辑应用
              </DropdownMenuItem>
              <DropdownMenuItem
                onClick={() => {
                  navigate(`/${encodeURIComponent(appName)}/schemas`)
                  if (variant !== "page") closeSidebarIfMobile()
                }}
              >
                Schema 管理
              </DropdownMenuItem>
              {/*
            <DropdownMenuItem
              onClick={() => {
                navigate(`/${encodeURIComponent(appName)}/client`)
                if (variant === "sidebar") closeSidebarIfMobile()
              }}
            >
              <Eye />
              客户端配置
            </DropdownMenuItem>
            */}
              <DropdownMenuItem
                onClick={() => setRestartConfirmOpen(true)}
                disabled={!canRestart || restartAppMutation.isPending}
                title={
                  !canRestart
                    ? "请先在应用信息中配置 K8s 命名空间与 Deployment"
                    : restartAppMutation.isPending
                      ? "重启中…"
                      : "重启应用"
                }
              >
                重启应用
              </DropdownMenuItem>
              <DropdownMenuItem
                onClick={() => setDeleteAppOpen(true)}
                disabled={deleteAppMutation.isPending}
                title={deleteAppMutation.isPending ? "删除中…" : "删除应用"}
                variant="destructive"
              >
                删除应用
              </DropdownMenuItem>
            </DropdownMenuGroup>
          </OptionalSubmenu>
          {variant === "page" ||
          (variant === "topbar" &&
            Boolean(currentVersion) &&
            versions.length > 0) ? (
            <>
              {variant !== "topbar" ? <DropdownMenuSeparator /> : null}
              <OptionalSubmenu enabled={variant === "topbar"} label="版本管理">
                <DropdownMenuGroup>
                  <DropdownMenuLabel className="sr-only">
                    版本
                  </DropdownMenuLabel>
                  <DropdownMenuItem onClick={() => setEditVersionOpen(true)}>
                    编辑版本
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    disabled={
                      isCurrentProduction || publishProductionMutation.isPending
                    }
                    title={
                      isCurrentProduction
                        ? "当前已是生产版本"
                        : publishProductionMutation.isPending
                          ? "发布中…"
                          : "将当前查看的版本设为线上生产版本"
                    }
                    onClick={() => setPublishConfirmOpen(true)}
                  >
                    发布为生产版本
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => setCreateVersionOpen(true)}>
                    创建版本
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    variant="destructive"
                    disabled={
                      !canDeleteVersion || deleteVersionMutation.isPending
                    }
                    title={
                      !canDeleteVersion
                        ? "至少保留一个版本"
                        : deleteVersionMutation.isPending
                          ? "删除中…"
                          : "删除当前版本"
                    }
                    onClick={() => setDeleteVersionOpen(true)}
                  >
                    删除版本
                  </DropdownMenuItem>
                </DropdownMenuGroup>
                <DropdownMenuSeparator />
                <DropdownMenuGroup>
                  <DropdownMenuLabel className="sr-only">
                    切换版本
                  </DropdownMenuLabel>
                  {versions.map((v) => (
                    <DropdownMenuItem
                      key={v.name}
                      onClick={() => handleVersionChange(v.name)}
                    >
                      {v.name}
                      {v.name === currentVersion ? (
                        <span className="ml-auto">当前</span>
                      ) : null}
                    </DropdownMenuItem>
                  ))}
                </DropdownMenuGroup>
              </OptionalSubmenu>
            </>
          ) : null}
          {variant === "topbar" && showVersionOverview ? (
            <>
              <DropdownMenuGroup>
                <DropdownMenuSub>
                  <DropdownMenuSubTrigger>版本管理</DropdownMenuSubTrigger>
                  <DropdownMenuSubContent className="w-48! max-w-[calc(100vw-1rem)] min-w-0!">
                    <DropdownMenuGroup>
                      <DropdownMenuItem
                        onClick={() => setCreateVersionOpen(true)}
                      >
                        创建版本
                      </DropdownMenuItem>
                    </DropdownMenuGroup>
                    {versions.length > 0 ? (
                      <>
                        <DropdownMenuSeparator />
                        <DropdownMenuGroup>
                          <DropdownMenuLabel className="sr-only">
                            进入版本
                          </DropdownMenuLabel>
                          {versions.map((v) => (
                            <DropdownMenuItem
                              key={v.name}
                              onClick={() => handleVersionChange(v.name)}
                            >
                              <span className="min-w-0 truncate">{v.name}</span>
                              {v.name === productionVersionName ? (
                                <span className="ml-auto shrink-0 text-xs text-muted-foreground">
                                  生产
                                </span>
                              ) : null}
                            </DropdownMenuItem>
                          ))}
                        </DropdownMenuGroup>
                      </>
                    ) : null}
                  </DropdownMenuSubContent>
                </DropdownMenuSub>
              </DropdownMenuGroup>
            </>
          ) : null}
          {variant === "topbar" &&
          updatedAt &&
          !Number.isNaN(Date.parse(updatedAt)) ? (
            <>
              <DropdownMenuSeparator />
              <div className="px-1.5 py-1 text-xs text-muted-foreground">
                更新于{" "}
                {new Date(updatedAt).toLocaleString("zh-CN", { hour12: false })}
              </div>
            </>
          ) : null}
        </DropdownMenuContent>
      </DropdownMenu>
    </>
  )
}
