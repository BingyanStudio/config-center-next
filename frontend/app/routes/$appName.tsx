import { useEffect, useMemo, useState } from "react"
import { Link, useParams, type MetaFunction } from "react-router"
import { ArrowUpRight, Braces, Eye, Wrench } from "lucide-react"

import { ApplicationDetailKvTable } from "~/components/app"
import { TableFrame } from "~/components/layouts"
import { buttonVariants } from "~/components/ui/button"
import { Field, FieldLabel } from "~/components/ui/field"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "~/components/ui/select"
import { SkeletonBox } from "skullet/react"
import { useApplicationQuery } from "~/hooks/use-applications"
import { useVersionsQuery } from "~/hooks/use-versions"
import { buildVersionSelectItems } from "~/lib/format/version-select-items"
import { throwIfQueryError } from "~/lib/errors/query"
import { cn } from "~/lib/utils"
import { pageTitle } from "@config"

export const meta: MetaFunction = ({ params }) => {
  const name = params.appName ?? ""
  return [{ title: pageTitle(name) }]
}

export default function AppNamePage() {
  const { appName } = useParams<{ appName: string }>()

  const {
    data: appDetail,
    isPending,
    isError,
    error,
  } = useApplicationQuery(appName, {
    enabled: Boolean(appName),
  })

  const {
    data: versions,
    isPending: versionsPending,
    isError: versionsIsError,
  } = useVersionsQuery(appName, {
    enabled: Boolean(appName),
  })

  throwIfQueryError(isError, error)

  const versionItems = useMemo(
    () =>
      buildVersionSelectItems(versions ?? [], appDetail?.current_version_name),
    [versions, appDetail?.current_version_name]
  )

  const defaultPickedVersion = useMemo(() => {
    const vals = versionItems.map((i) => i.value)
    if (vals.length === 0) return null
    const prod = appDetail?.current_version_name
    if (prod && vals.includes(prod)) return prod
    return vals[0] ?? null
  }, [versionItems, appDetail?.current_version_name])

  const [pickedVersion, setPickedVersion] = useState<string | null>(
    defaultPickedVersion
  )

  useEffect(() => {
    if (versionItems.length === 0) {
      setPickedVersion(null)
      return
    }
    setPickedVersion((prev) => {
      if (prev != null && versionItems.some((i) => i.value === prev)) {
        return prev
      }
      return defaultPickedVersion
    })
  }, [versionItems, defaultPickedVersion])

  const displayName = appDetail?.name ?? appName ?? "—"
  const appSeg = appName ? encodeURIComponent(appName) : ""
  const toManageApp =
    appName != null &&
    appName !== "" &&
    pickedVersion != null &&
    pickedVersion !== ""
      ? `/${appSeg}/${encodeURIComponent(pickedVersion)}`
      : "#"
  const toSchemas =
    appName != null && appName !== "" ? `/${appSeg}/schemas` : "#"
  const toClient = appName != null && appName !== "" ? `/${appSeg}/client` : "#"

  const linkClass = cn(
    buttonVariants({ variant: "outline", size: "default" }),
    "inline-flex h-auto! w-full items-center justify-between gap-2 py-2! font-normal"
  )

  const manageAppLinkClass = cn(
    buttonVariants({ variant: "outline", size: "default" }),
    "inline-flex h-8 w-full shrink-0 items-center justify-between gap-2 px-3 font-normal sm:w-auto"
  )

  return (
    <div className="mx-auto max-w-2xl px-4">
      <header className="my-4 flex flex-col items-start gap-1">
        <span className="text-sm text-muted-foreground">应用概览</span>
        <h1 className="text-2xl font-medium tracking-tight">{displayName}</h1>
      </header>

      <div className="mt-2">
        <TableFrame>
          <ApplicationDetailKvTable
            appName={appName}
            appDetail={appDetail}
            isPending={isPending}
            variant="app"
          />
        </TableFrame>
      </div>

      <nav className="mt-6 flex flex-col gap-2" aria-label="应用配置入口">
        <div className="flex flex-col gap-2 sm:flex-row sm:items-end sm:gap-2">
          <Field className="min-w-0 flex-1">
            <FieldLabel htmlFor="app-version-jump">选择版本</FieldLabel>
            {versionsPending ? (
              <div role="status" aria-label="正在加载版本列表" aria-busy="true">
                <span aria-hidden="true">
                  <SkeletonBox width="100%" height="1.875rem" radius="var(--radius-sm)" />
                </span>
              </div>
            ) : versionsIsError ? (
              <p className="py-1.5 text-sm text-destructive">
                版本列表加载失败
              </p>
            ) : (
              <Select
                items={versionItems}
                value={pickedVersion ?? undefined}
                onValueChange={(v) => {
                  if (v != null) setPickedVersion(v)
                }}
                disabled={versionItems.length === 0}
              >
                <SelectTrigger
                  id="app-version-jump"
                  className="w-full max-w-full min-w-0"
                >
                  <SelectValue
                    placeholder={
                      versionItems.length === 0 ? "暂无版本" : "选择版本"
                    }
                  />
                </SelectTrigger>
                <SelectContent
                  align="center"
                  className="min-w-(--anchor-width)"
                >
                  <SelectGroup>
                    {versionItems.map((it) => (
                      <SelectItem key={it.value} value={it.value}>
                        {it.label}
                      </SelectItem>
                    ))}
                  </SelectGroup>
                </SelectContent>
              </Select>
            )}
          </Field>
          <Link
            className={cn(
              manageAppLinkClass,
              (pickedVersion == null || pickedVersion === "") &&
                "pointer-events-none opacity-50"
            )}
            to={toManageApp}
            title={
              pickedVersion == null || pickedVersion === ""
                ? "请先选择版本"
                : "进入该版本的配置管理"
            }
            aria-disabled={pickedVersion == null || pickedVersion === ""}
            onClick={(e) => {
              if (pickedVersion == null || pickedVersion === "" || !appName) {
                e.preventDefault()
              }
            }}
          >
            <div className="flex flex-row items-center gap-2">
              <Wrench className="size-4 shrink-0 opacity-70" />
              <span>管理应用</span>
            </div>
            <ArrowUpRight className="size-4 shrink-0 opacity-70" />
          </Link>
        </div>
        <span className="mt-2 text-sm font-medium">通用配置</span>
        <Link className={linkClass} to={toSchemas}>
          <div className="flex flex-row items-center gap-2">
            <Braces className="size-5 shrink-0 opacity-70" />
            <span>管理 Schema 配置</span>
          </div>
          <ArrowUpRight className="size-5 shrink-0 opacity-70" />
        </Link>
        {/*
        <Link className={linkClass} to={toClient}>
          <div className="flex flex-row items-center gap-2">
            <Eye className="size-5 shrink-0 opacity-70" />
            <span>查看 Client 配置</span>
          </div>
          <ArrowUpRight className="size-5 shrink-0 opacity-70" />
        </Link>
        */}
      </nav>
    </div>
  )
}
