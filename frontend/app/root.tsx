import { memo, useEffect, useLayoutEffect, useRef, useState } from "react"
import {
  Links,
  Meta,
  Outlet,
  Scripts,
  ScrollRestoration,
  isRouteErrorResponse,
  useLocation,
  type MetaFunction,
} from "react-router"
import { QueryClientProvider } from "@tanstack/react-query"
import { CircleAlert } from "lucide-react"

import type { Route } from "./+types/root"
import "./app.css"
import "skullet/styles.css"
import { AppSidebar, Topbar } from "./components/layouts"
import { Toaster } from "~/components/ui/sonner"
import { checkHealth } from "~/lib/api/client"
import { formatApiErrorMessage } from "~/lib/errors/api"
import { queryClient } from "~/lib/query-client"
import {
  SIDEBAR_MD_UP_MEDIA_QUERY,
  useAuthStore,
  useSidebarStore,
} from "./store"
import { cn } from "~/lib/utils"
import { ActionTooltip, TooltipProvider } from "~/components/ui/tooltip"
import { useMainScrollRestoration } from "~/hooks/use-main-scroll-restoration"
import { branding, layout } from "@config"

export const meta: MetaFunction = () => [{ title: branding.name }]

function FooterClock() {
  const [label, setLabel] = useState(() => new Date().toLocaleString())
  useEffect(() => {
    const id = window.setInterval(() => {
      setLabel(new Date().toLocaleString())
    }, 1000)
    return () => window.clearInterval(id)
  }, [])
  return (
    <time
      className="shrink-0 font-mono text-muted-foreground tabular-nums"
      suppressHydrationWarning
    >
      {label}
    </time>
  )
}

const LayoutFooter = memo(function LayoutFooter({
  healthStatus,
}: {
  healthStatus: "loading" | "ok" | "error"
}) {
  return (
    <footer className="mt-8 flex w-full min-w-0 items-center justify-between gap-3 px-4 py-3 text-xs text-muted-foreground">
      <ActionTooltip content="加载时健康状态">
        <span tabIndex={0}>{healthStatus}</span>
      </ActionTooltip>
      <FooterClock />
    </footer>
  )
})

export function Layout({ children }: { children: React.ReactNode }) {
  const sidebarOpen = useSidebarStore((s) => s.openSidebar)
  const setOpenSidebar = useSidebarStore((s) => s.setOpenSidebar)
  const hydrateAuth = useAuthStore((s) => s.hydrateFromStorage)
  const location = useLocation()
  const mainRef = useRef<HTMLElement>(null)
  useMainScrollRestoration(mainRef)
  const { pathname } = location
  const [healthStatus, setHealthStatus] = useState<"loading" | "ok" | "error">(
    "loading"
  )

  useLayoutEffect(() => {
    setOpenSidebar(window.matchMedia(SIDEBAR_MD_UP_MEDIA_QUERY).matches)
  }, [setOpenSidebar])

  useLayoutEffect(() => {
    if (pathname.replace(/\/+$/, "") === "/oauth") {
      setOpenSidebar(false)
    }
  }, [pathname, setOpenSidebar])

  useEffect(() => {
    hydrateAuth()
  }, [hydrateAuth])

  useEffect(() => {
    let cancelled = false
    setHealthStatus("loading")
    checkHealth()
      .then((data) => {
        if (cancelled) return
        setHealthStatus(data === "ok" ? "ok" : "error")
      })
      .catch(() => {
        if (cancelled) return
        setHealthStatus("error")
      })
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <html
      lang="zh-CN"
      style={
        {
          "--brand": branding.color,
          "--sidebar-width": layout.sidebarWidth,
          "--radius": layout.radius,
          "--brand-primary-light": branding.primary.light.background,
          "--brand-primary-foreground-light": branding.primary.light.foreground,
          "--brand-primary-dark": branding.primary.dark.background,
          "--brand-primary-foreground-dark": branding.primary.dark.foreground,
        } as React.CSSProperties
      }
    >
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <link rel="icon" href={branding.favicon} />
        <Meta />
        <Links />
      </head>
      <body className="flex h-screen flex-col overflow-hidden">
        <QueryClientProvider client={queryClient}>
          <TooltipProvider>
            <div
              data-vaul-drawer-wrapper=""
              className="flex h-dvh w-full flex-col overflow-hidden bg-background"
            >
              <Topbar />
              <div
                id="app-drawer-mount"
                className="relative isolate z-0 flex h-[calc(100dvh-var(--topbar-height))] overflow-hidden"
              >
                <div
                  className={cn(
                    "absolute top-0 left-0 z-30 h-full w-(--sidebar-width) shrink-0 overflow-hidden transition-transform duration-300 ease-in-out",
                    sidebarOpen ? "translate-x-0" : "-translate-x-full",
                    "md:relative md:left-auto md:z-auto md:translate-x-0 md:transition-[width]",
                    sidebarOpen ? "md:w-(--sidebar-width)" : "md:w-0"
                  )}
                >
                  <div
                    className={cn(
                      "h-full w-(--sidebar-width) transition-transform duration-300 ease-in-out",
                      sidebarOpen ? "md:translate-x-0" : "md:-translate-x-full"
                    )}
                  >
                    <AppSidebar />
                  </div>
                </div>

                <main
                  ref={mainRef}
                  className={cn(
                    "h-full w-full min-w-0 overflow-auto transition-transform duration-300 ease-in-out md:translate-x-0",
                    sidebarOpen
                      ? "translate-x-(--sidebar-width)"
                      : "translate-x-0"
                  )}
                >
                  <div className="flex min-h-full flex-col">
                    <div className="flex-1">{children}</div>
                    <LayoutFooter healthStatus={healthStatus} />
                  </div>
                </main>

                <Toaster />
              </div>
            </div>
          </TooltipProvider>
        </QueryClientProvider>
        <ScrollRestoration />
        <Scripts />
      </body>
    </html>
  )
}

export default function App() {
  return <Outlet />
}

function routeErrorDataText(data: unknown): string | undefined {
  if (typeof data === "string" && data.trim()) return data
  if (data && typeof data === "object" && "message" in data) {
    const m = (data as { message?: unknown }).message
    if (typeof m === "string" && m.trim()) return m
  }
  return undefined
}

function getErrorPresentation(error: unknown): {
  statusLabel: string
  title: string
  description: string
  devStack?: string
} {
  if (isRouteErrorResponse(error)) {
    const status = error.status
    const fromData = routeErrorDataText(error.data)
    const title =
      status === 404
        ? "页面未找到"
        : status === 401
          ? "未授权"
          : status === 403
            ? "无权访问"
            : status >= 500
              ? "服务器错误"
              : "请求失败"
    const description =
      fromData ??
      (error.statusText?.trim()
        ? error.statusText
        : status === 404
          ? "请求的资源不存在或链接有误。"
          : "请稍后重试，或返回首页。")
    return {
      statusLabel: String(status),
      title,
      description,
    }
  }

  if (error instanceof Error) {
    return {
      statusLabel: "!",
      title: "全坏了",
      description: formatApiErrorMessage(
        error,
        error.message || "发生了未知错误"
      ),
      devStack: import.meta.env.DEV ? error.stack : undefined,
    }
  }

  return {
    statusLabel: "!",
    title: "全坏了",
    description: "发生了未知错误",
  }
}

export function ErrorBoundary({ error }: Route.ErrorBoundaryProps) {
  const { statusLabel, title, description, devStack } =
    getErrorPresentation(error)

  return (
    <div className="flex min-h-[70dvh] w-full flex-col items-center justify-center px-4 py-10">
      <div
        role="alert"
        className={cn(
          "mx-auto flex w-full max-w-md flex-col items-center justify-center gap-4"
        )}
      >
        <CircleAlert className="size-16 text-destructive" aria-hidden />
        <div className="space-y-2 text-center">
          <h1 className="text-xl font-medium">{title}</h1>
          <p className="text-center text-base leading-relaxed text-muted-foreground">
            {description}
          </p>
        </div>
        {devStack ? (
          <pre
            className="max-h-40 w-full overflow-auto rounded-lg border border-border bg-muted/40 p-3 text-left text-sm wrap-break-word whitespace-pre-wrap text-muted-foreground"
            tabIndex={0}
          >
            {devStack}
          </pre>
        ) : null}
      </div>
    </div>
  )
}
