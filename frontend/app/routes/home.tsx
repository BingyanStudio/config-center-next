import { Link, type MetaFunction } from "react-router"
import { ArrowUpRight, Box, ListFilter } from "lucide-react"
import { useMemo, useState } from "react"
import { Skeleton } from "skullet/react"

import { AppExternalAccessBadge } from "~/components/app"
import { TableFrame } from "~/components/layouts"
import { Button, buttonVariants } from "~/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu"
import { Input } from "~/components/ui/input"
import { ValueSkeleton } from "~/components/ui/value-skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "~/components/ui/table"
import { useApplicationsQueryWithParams } from "~/hooks/use-applications"
import { cn } from "~/lib/utils"
import { useAuthStore } from "~/store"
import { branding } from "@config"

export const meta: MetaFunction = () => [{ title: branding.name }]

function AppItem({
  app,
}: {
  app: { name: string; comment?: string; allow_external?: boolean }
}) {
  return (
    <Link
      className={cn(
        buttonVariants({ variant: "outline", size: "default" }),
        "inline-flex h-auto! w-full items-center justify-between gap-2 py-2! font-normal"
      )}
      to={`/${encodeURIComponent(app.name)}`}
    >
      <div className="flex min-w-0 items-center gap-3">
        <Box className="size-5 shrink-0 opacity-70" />
        <div className="min-w-0">
          <p className="truncate text-left">{app.name}</p>
          <p className="truncate text-muted-foreground">
            {app.comment || "无备注"}
          </p>
        </div>
      </div>
      <div className="flex shrink-0 items-center gap-2">
        {app.allow_external ? (
          <AppExternalAccessBadge className="shrink-0 self-center" />
        ) : null}
        <ArrowUpRight className="size-5 opacity-70 transition-[translate,opacity] duration-150 ease-out group-hover/button:translate-x-0.5 group-hover/button:-translate-y-0.5 group-hover/button:opacity-100 motion-reduce:transition-none motion-reduce:group-hover/button:translate-0" />
      </div>
    </Link>
  )
}

const sampleApps = [
  { name: "example-service", comment: "应用配置与服务信息" },
  { name: "another-service", comment: "应用配置与服务信息" },
  { name: "internal-service", comment: "应用配置与服务信息" },
  { name: "gateway-service", comment: "应用配置与服务信息" },
  { name: "worker-service", comment: "应用配置与服务信息" },
  { name: "platform-service", comment: "应用配置与服务信息" },
]
const RECENT_APPS_LIMIT = 3
const recentSampleApps = sampleApps.slice(0, RECENT_APPS_LIMIT)

function AppList({
  apps,
  label,
  sample = sampleApps,
}: {
  apps: typeof sampleApps | null
  label: string
  sample?: typeof sampleApps
}) {
  return (
    <Skeleton data={apps} sample={sample} label={label}>
      {(items) => (
        <div className="flex flex-col gap-2">
          {items.map((app) => (
            <AppItem key={app.name} app={app} />
          ))}
        </div>
      )}
    </Skeleton>
  )
}

export default function HomePage() {
  const isAuthenticated = useAuthStore((s) => !!s.adminToken)
  if (!isAuthenticated) {
    return null
  }

  const [sort, setSort] = useState<
    | "updated_desc"
    | "updated_asc"
    | "created_desc"
    | "created_asc"
    | "name_asc"
    | "name_desc"
  >("updated_desc")
  const [external, setExternal] = useState<"all" | "true" | "false">("all")
  const [nameFilter, setNameFilter] = useState("")

  const params = useMemo(() => {
    const order =
      sort === "name_asc"
        ? "name"
        : sort === "name_desc"
          ? "-name"
          : sort === "created_desc"
            ? "-created_at"
            : sort === "created_asc"
              ? "created_at"
              : sort === "updated_asc"
                ? "updated_at"
                : "-updated_at"

    return {
      order,
      allow_external:
        external === "all" ? undefined : external === "true" ? true : false,
      name: nameFilter.trim() || undefined,
    }
  }, [external, nameFilter, sort])

  const {
    data: apps,
    isPending,
    isError,
    error,
  } = useApplicationsQueryWithParams(params)

  const appList = apps ?? []
  const hasActiveFilter = external !== "all" || Boolean(nameFilter.trim())

  const recentApps = useMemo(
    () =>
      [...appList]
        .sort((a, b) => {
          const ta = Date.parse(a.updated_at || "")
          const tb = Date.parse(b.updated_at || "")
          return (Number.isNaN(tb) ? 0 : tb) - (Number.isNaN(ta) ? 0 : ta)
        })
        .slice(0, RECENT_APPS_LIMIT),
    [appList]
  )

  const sortedApps = appList
  const stats = useMemo(() => {
    const appCount = appList.length
    const externalEnabledCount = appList.filter(
      (app) => app.allow_external
    ).length
    const k8sConfiguredCount = appList.filter(
      (app) => app.k8s_namespace?.trim() && app.k8s_deployment?.trim()
    ).length
    const commentedCount = appList.filter((app) => app.comment?.trim()).length

    return {
      appCount,
      externalEnabledCount,
      k8sConfiguredCount,
      commentedCount,
    }
  }, [appList])

  const linkClass = cn(
    buttonVariants({ variant: "outline", size: "default" }),
    "inline-flex h-auto! w-full items-center justify-between gap-2 py-2! font-normal"
  )

  return (
    <div className="mx-auto max-w-2xl px-4">
      <header className="my-4 flex flex-col items-start gap-1">
        <span className="text-sm text-muted-foreground">总览</span>
        <h1 className="text-2xl font-medium tracking-tight">{branding.name}</h1>
      </header>

      <TableFrame>
        <Table className="table-fixed">
          <TableHeader>
            <TableRow>
              <TableHead className="font-medium">
                {hasActiveFilter ? "统计（当前筛选）" : "统计"}
              </TableHead>
              <TableHead className="font-medium">值</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow>
              <TableCell className="font-medium">应用数量</TableCell>
              <TableCell>
                {isPending ? (
                  <ValueSkeleton width="2rem" />
                ) : isError ? (
                  "—"
                ) : (
                  <span>{stats.appCount}</span>
                )}
              </TableCell>
            </TableRow>
            <TableRow>
              <TableCell className="font-medium">允许外网访问</TableCell>
              <TableCell>
                {isPending ? (
                  <ValueSkeleton width="2rem" />
                ) : isError ? (
                  "—"
                ) : (
                  <span>{stats.externalEnabledCount}</span>
                )}
              </TableCell>
            </TableRow>
            <TableRow>
              <TableCell className="font-medium">已配置 K8s</TableCell>
              <TableCell>
                {isPending ? (
                  <ValueSkeleton width="2rem" />
                ) : isError ? (
                  "—"
                ) : (
                  <span>{stats.k8sConfiguredCount}</span>
                )}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </TableFrame>

      <nav className="my-4 flex flex-col gap-2" aria-label="应用入口">
        <span className="text-sm font-medium">最近修改</span>
        {isError ? (
          <div className="rounded-lg border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm text-destructive">
            {error?.message || "加载应用失败"}
          </div>
        ) : !isPending && recentApps.length === 0 ? (
          <div className="px-3 py-6 text-center text-sm text-muted-foreground">
            暂无应用
          </div>
        ) : (
          <AppList
            apps={isPending ? null : recentApps}
            sample={recentSampleApps}
            label="正在加载最近修改的应用"
          />
        )}
        <div className="mt-4 flex items-center justify-between gap-2">
          <span className="text-sm font-medium">
            {hasActiveFilter ? "筛选结果" : "所有应用"}(
            {isPending || isError ? "—" : appList.length})
          </span>
          <DropdownMenu>
            <DropdownMenuTrigger>
              <Button
                variant="outline"
                size="sm"
                className="inline-flex items-center gap-1"
              >
                <ListFilter className="size-4" />
                筛选条件
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="min-w-56">
              <DropdownMenuGroup>
                <DropdownMenuLabel className="sr-only">筛选</DropdownMenuLabel>
                <DropdownMenuRadioGroup
                  value={external}
                  onValueChange={(v) => setExternal(v as typeof external)}
                >
                  <DropdownMenuRadioItem value="all">
                    全部应用
                  </DropdownMenuRadioItem>
                  <DropdownMenuRadioItem value="true">
                    允许外网访问
                  </DropdownMenuRadioItem>
                  <DropdownMenuRadioItem value="false">
                    不允许外网访问
                  </DropdownMenuRadioItem>
                </DropdownMenuRadioGroup>
              </DropdownMenuGroup>

              <DropdownMenuSeparator />
              <DropdownMenuGroup>
                <DropdownMenuLabel className="sr-only">排序</DropdownMenuLabel>
                <DropdownMenuRadioGroup
                  value={sort}
                  onValueChange={(v) => setSort(v as typeof sort)}
                >
                  <DropdownMenuRadioItem value="name_asc">
                    按名称 A→Z 排序
                  </DropdownMenuRadioItem>
                  <DropdownMenuRadioItem value="name_desc">
                    按名称 Z→A 排序
                  </DropdownMenuRadioItem>
                  <DropdownMenuSeparator />
                  <DropdownMenuRadioItem value="updated_desc">
                    按最近更新降序
                  </DropdownMenuRadioItem>
                  <DropdownMenuRadioItem value="updated_asc">
                    按最近更新升序
                  </DropdownMenuRadioItem>
                  <DropdownMenuSeparator />

                  <DropdownMenuRadioItem value="created_desc">
                    按创建时间降序
                  </DropdownMenuRadioItem>
                  <DropdownMenuRadioItem value="created_asc">
                    按创建时间升序
                  </DropdownMenuRadioItem>
                </DropdownMenuRadioGroup>
              </DropdownMenuGroup>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
        {isError ? (
          <div className="rounded-lg border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm text-destructive">
            {error?.message || "加载应用失败"}
          </div>
        ) : !isPending && appList.length === 0 ? (
          <div className="px-3 py-6 text-center text-sm text-muted-foreground">
            暂无应用
          </div>
        ) : (
          <AppList
            apps={isPending ? null : sortedApps}
            label="正在加载应用列表"
          />
        )}
      </nav>
    </div>
  )
}
