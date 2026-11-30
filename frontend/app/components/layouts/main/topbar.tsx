import { Button } from "~/components/ui/button"
import { ActionTooltip } from "~/components/ui/tooltip"
import { Ellipsis, PanelLeft, Plus } from "lucide-react"
import { useState } from "react"
import { useLocation, useMatches, useNavigate } from "react-router"
import { useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"
import { AppDialog } from "~/components/dialog"
import { AppActionsDropdown } from "~/components/app"
import {
  applicationQueryKeys,
  useApplicationQuery,
} from "~/hooks/use-applications"
import { useVersionsQuery } from "~/hooks/use-versions"
import { userApiKeyQueryKey } from "~/hooks/use-user-api-keys"
import { getMcpUrl } from "~/lib/api/mcp-url"
import { useMcpUiStore } from "~/store/mcp-ui-store"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu"
import { useAuthStore, useSidebarStore } from "~/store"
import { TopbarBreadcrumb } from "./topbar-breadcrumb"
import { branding } from "@config"

export default function Topbar() {
  const setSidebarOpen = useSidebarStore((s) => s.setOpenSidebar)
  const sidebarOpen = useSidebarStore((s) => s.openSidebar)
  const isAuthenticated = useAuthStore((s) => !!s.adminToken)
  const [createOpen, setCreateOpen] = useState(false)
  const setCreatingKey = useMcpUiStore((s) => s.setCreatingKey)
  const deletingKey = useMcpUiStore((s) => s.deletingKey)
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const matches = useMatches()
  const params = matches.at(-1)?.params
  const appName = params?.appName
  const version = params?.version
  const isHome = pathname === "/"
  const isMcpPage = pathname.replace(/\/+$/, "") === "/keys"
  const queryClient = useQueryClient()
  const { data: app } = useApplicationQuery(appName, {
    enabled: isAuthenticated && Boolean(appName),
  })
  const { data: versions } = useVersionsQuery(appName, {
    enabled: isAuthenticated && Boolean(appName),
  })

  async function copyPageLink() {
    try {
      await navigator.clipboard.writeText(window.location.href)
      toast.success("页面链接已复制")
    } catch {
      toast.error("复制失败，请手动复制地址")
    }
  }

  async function copyMcpUrl() {
    try {
      await navigator.clipboard.writeText(getMcpUrl(window.location.origin))
      toast.success("MCP 地址已复制")
    } catch {
      toast.error("复制失败，请在 MCP 管理页面手动复制")
    }
  }

  return (
    <div className="z-50 h-(--topbar-height) w-full border-b border-border bg-background py-0 pr-3 pl-1">
      <div className="flex h-full flex-row items-center justify-between gap-2">
        <div className="flex min-w-0 flex-1 items-center gap-0.5">
          <ActionTooltip
            content={sidebarOpen ? "收起侧栏" : "展开侧栏"}
            side="bottom"
          >
            <Button
              variant="ghost"
              size="icon"
              onClick={() => setSidebarOpen(!sidebarOpen)}
              aria-label={sidebarOpen ? "收起侧栏" : "展开侧栏"}
              aria-expanded={sidebarOpen}
            >
              <PanelLeft size={24} />
            </Button>
          </ActionTooltip>
          <ActionTooltip content="返回首页" side="bottom">
            <Button
              variant="ghost"
              aria-label={branding.name}
              onClick={() => navigate("/")}
              className="px-1!"
            >
              {branding.header.showLogo ? (
                <img
                  src={branding.logo}
                  alt=""
                  className="shrink-0"
                  style={{
                    width: branding.header.logoWidth,
                    height: branding.header.logoHeight,
                    objectFit: branding.header.logoFit,
                  }}
                />
              ) : null}
              {branding.header.showName ? <span>{branding.name}</span> : null}
            </Button>
          </ActionTooltip>
          <div className="hidden md:block">
            <TopbarBreadcrumb />
          </div>
        </div>
        <div className="flex shrink-0 items-center gap-1">
          {isAuthenticated && pathname.replace(/\/+$/, "") !== "/oauth" ? (
            <>
              <AppDialog
                type="create"
                trigger={null}
                open={createOpen}
                onOpenChange={setCreateOpen}
              />
              <ActionTooltip content="创建新应用" side="bottom">
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={() => setCreateOpen(true)}
                  aria-label="创建新应用"
                >
                  <Plus size={24} />
                </Button>
              </ActionTooltip>
              {appName && app ? (
                <AppActionsDropdown
                  key={appName}
                  variant="topbar"
                  appName={appName}
                  activeRouteAppName={appName}
                  currentVersion={version ?? ""}
                  productionVersionName={app.current_version_name}
                  versions={versions ?? []}
                  showVersionOverview={!version && versions !== undefined}
                  k8sNamespace={app.k8s_namespace}
                  k8sDeployment={app.k8s_deployment}
                  updatedAt={app.updated_at}
                />
              ) : (
                <DropdownMenu>
                  <ActionTooltip content="更多操作" side="bottom">
                    <DropdownMenuTrigger
                      render={<Button variant="ghost" size="icon" />}
                    >
                      <Ellipsis size={24} />
                      <span className="sr-only">更多操作</span>
                    </DropdownMenuTrigger>
                  </ActionTooltip>
                  <DropdownMenuContent
                    align="end"
                    sideOffset={8}
                    className="w-48! max-w-[calc(100vw-1rem)] min-w-0!"
                  >
                    <DropdownMenuGroup>
                      <DropdownMenuItem onClick={() => void copyPageLink()}>
                        复制页面链接
                      </DropdownMenuItem>
                      {isHome ? (
                        <>
                          <DropdownMenuItem onClick={() => setCreateOpen(true)}>
                            创建新应用
                          </DropdownMenuItem>
                          <DropdownMenuItem
                            onClick={() =>
                              void queryClient.invalidateQueries({
                                queryKey: applicationQueryKeys.all,
                              })
                            }
                          >
                            刷新应用列表
                          </DropdownMenuItem>
                        </>
                      ) : null}
                      {isMcpPage ? (
                        <>
                          <DropdownMenuItem
                            disabled={deletingKey}
                            onClick={() => setCreatingKey(true)}
                          >
                            新增 API Key
                          </DropdownMenuItem>
                          <DropdownMenuItem onClick={() => void copyMcpUrl()}>
                            复制 MCP 地址
                          </DropdownMenuItem>
                          <DropdownMenuItem
                            onClick={() =>
                              void queryClient.invalidateQueries({
                                queryKey: userApiKeyQueryKey,
                              })
                            }
                          >
                            刷新 API Key 列表
                          </DropdownMenuItem>
                        </>
                      ) : null}
                    </DropdownMenuGroup>
                  </DropdownMenuContent>
                </DropdownMenu>
              )}
            </>
          ) : null}
        </div>
      </div>
    </div>
  )
}
