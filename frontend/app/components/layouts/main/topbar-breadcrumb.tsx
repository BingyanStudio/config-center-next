"use client"

import { Link, useLocation } from "react-router"

import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "~/components/ui/breadcrumb"
import { buttonVariants } from "~/components/ui/button"
import { useApplicationQuery } from "~/hooks/use-applications"
import { cn } from "~/lib/utils"

type ParsedPath =
  | { kind: "home" }
  | { kind: "account"; label: string }
  | { kind: "appOnly"; appName: string }
  | { kind: "appVersion"; appName: string; version: string }
  | { kind: "schemas"; appName: string }
  | { kind: "client"; appName: string }

function parseProtectedPath(pathname: string): ParsedPath {
  const clean = pathname.replace(/\/+$/, "") || "/"
  if (clean === "/") return { kind: "home" }
  if (clean === "/session") return { kind: "account", label: "会话状态" }
  if (clean === "/keys") return { kind: "account", label: "MCP 管理" }

  const parts = clean
    .split("/")
    .filter(Boolean)
    .map((s) => decodeURIComponent(s))
  if (parts.length === 0) return { kind: "home" }
  if (parts.length === 1) return { kind: "appOnly", appName: parts[0] }

  const appName = parts[0]
  const second = parts[1]
  if (second === "schemas") return { kind: "schemas", appName }
  if (second === "client") return { kind: "client", appName }
  return { kind: "appVersion", appName, version: second }
}

export function TopbarBreadcrumb() {
  const { pathname } = useLocation()
  const parsed = parseProtectedPath(pathname)
  const appName = "appName" in parsed ? parsed.appName : undefined

  const { data: appDetail } = useApplicationQuery(appName, {
    enabled: Boolean(appName),
  })

  if (pathname.includes("/oauth") || pathname.includes("/login")) {
    return null
  }

  if (parsed.kind === "home") {
    return null
  }

  if (parsed.kind === "account") {
    return (
      <Breadcrumb className="min-w-0 flex-1">
        <BreadcrumbList className="text-xs sm:text-sm">
          <BreadcrumbSeparator />
          <BreadcrumbItem className="min-w-0">
            <BreadcrumbPage className="truncate px-2 text-sm font-medium">
              {parsed.label}
            </BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>
    )
  }

  const displayName = appDetail?.name ?? parsed.appName ?? ""
  const appOverviewTo = `/${encodeURIComponent(parsed.appName)}`

  const tailLabel =
    parsed.kind === "appVersion"
      ? parsed.version
      : parsed.kind === "schemas"
        ? "Schema"
        : "客户端配置"

  const linkClass = "truncate max-w-[40vw] sm:max-w-56"
  const itemButtonClass = cn(
    buttonVariants({ variant: "ghost", size: "sm" }),
    "h-auto min-h-7! px-2! py-0.5 text-xs sm:text-sm"
  )

  if (parsed.kind === "appOnly") {
    return (
      <Breadcrumb className="min-w-0 flex-1">
        <BreadcrumbList className="text-xs sm:text-sm">
          <BreadcrumbSeparator />
          <BreadcrumbItem className="min-w-0">
            <BreadcrumbPage
              className={cn(itemButtonClass, "font-medium", linkClass)}
            >
              {displayName}
            </BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>
    )
  }

  return (
    <Breadcrumb className="min-w-0 flex-1">
      <BreadcrumbList className="text-xs sm:text-sm">
        <BreadcrumbSeparator />
        <BreadcrumbItem className="min-w-0">
          <BreadcrumbLink
            className={cn(itemButtonClass, linkClass)}
            render={<Link to={appOverviewTo} />}
          >
            {displayName}
          </BreadcrumbLink>
        </BreadcrumbItem>
        <BreadcrumbSeparator />
        <BreadcrumbItem className="min-w-0">
          <BreadcrumbPage
            className={cn(itemButtonClass, "font-medium", linkClass)}
          >
            {tailLabel}
          </BreadcrumbPage>
        </BreadcrumbItem>
      </BreadcrumbList>
    </Breadcrumb>
  )
}
