import { useNavigate, useParams } from "react-router"
import { useMemo, useState } from "react"
import { Skeleton } from "skullet/react"
import { AppActionsDropdown, AppExternalAccessBadge } from "~/components/app"
import { useApplicationsQueryWithParams } from "~/hooks/use-applications"
import { closeSidebarIfMobile, useAuthStore } from "~/store"
import { useVersionsQuery } from "~/hooks/use-versions"
import type { Application } from "~/types/application"
import type { ApplicationVersion } from "~/types/version"
import { Sidebar, SidebarItem } from "./sidebar"
import { SidebarAccount } from "./sidebar-account"
import { Inbox, CircleAlert } from "lucide-react"

export default function AppSidebar() {
  const navigate = useNavigate()
  const { appName } = useParams<{ appName: string }>()
  const selectedApp = appName ?? null
  const hasToken = useAuthStore((s) => !!s.adminToken)
  const [filterText, setFilterText] = useState("")
  const [external, setExternal] = useState<"all" | "true" | "false">("all")
  const [sort, setSort] = useState<
    | "updated_desc"
    | "updated_asc"
    | "created_desc"
    | "created_asc"
    | "name_asc"
    | "name_desc"
  >("updated_desc")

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
    }
  }, [external, sort])

  const {
    data: applications,
    isPending,
    isError,
    error,
  } = useApplicationsQueryWithParams(params, { enabled: hasToken })

  const searchTerm = filterText.trim().toLowerCase()
  const apps = useMemo(
    () =>
      searchTerm
        ? applications?.filter((app) =>
            app.name.toLowerCase().includes(searchTerm)
          )
        : applications,
    [applications, searchTerm]
  )
  const hasFilters = Boolean(searchTerm) || external !== "all"

  return (
    <Sidebar
      footer={hasToken ? <SidebarAccount /> : null}
      filterValue={filterText}
      onFilterChange={setFilterText}
      filterExternal={external}
      onFilterExternalChange={setExternal}
      sort={sort}
      onSortChange={setSort}
      onClearFilters={() => {
        setFilterText("")
        setExternal("all")
        setSort("updated_desc")
      }}
    >
      {isPending ? (
        <Skeleton loading label="正在加载应用导航">
          <div>
            {[
              "example-service",
              "another-service",
              "internal-service",
              "gateway-service",
              "worker-service",
              "platform-service",
            ].map((name, index) => (
              <SidebarItem
                key={name}
                isSelected={false}
                isLast={index === 5}
                onClick={() => {}}
              >
                <div className="flex min-w-0 flex-1 flex-col items-start gap-0 text-left">
                  <span>{name}</span>
                  <span className="opacity-75">应用配置与服务信息</span>
                </div>
              </SidebarItem>
            ))}
          </div>
        </Skeleton>
      ) : null}
      {isError ? (
        <div className="flex h-[75dvh] flex-col items-center justify-center gap-2">
          <CircleAlert className="size-16 text-muted-foreground" aria-hidden />
          <p className="text-center text-sm text-muted-foreground">
            {error?.message ?? "坏了，怎么爆了！"}
          </p>
        </div>
      ) : null}
      {apps && apps.length === 0 ? (
        <div className="flex h-[75dvh] flex-col items-center justify-center gap-2">
          <Inbox
            size={72}
            className={
              hasFilters
                ? "text-muted-foreground"
                : "text-destructive"
            }
          />
          <p className="text-center text-sm text-muted-foreground">
            {hasFilters ? "坏，没找到匹配的" : "坏，空空如也"}
          </p>
        </div>
      ) : null}
      {apps && apps.length > 0
        ? apps.map((app, index) => (
            <SidebarRowWithVersions
              key={app.name}
              app={app}
              index={index}
              total={apps.length}
              selectedApp={selectedApp}
              navigate={navigate}
            />
          ))
        : null}
    </Sidebar>
  )
}

function stubVersion(name: string): ApplicationVersion {
  return {
    id: "",
    name,
    comment: "",
    created_at: "",
    updated_at: "",
  }
}

function SidebarRowWithVersions({
  app,
  index,
  total,
  selectedApp,
  navigate,
}: {
  app: Application
  index: number
  total: number
  selectedApp: string | null
  navigate: ReturnType<typeof useNavigate>
}) {
  const { data: versionList } = useVersionsQuery(app.name, {
    enabled: selectedApp === app.name,
  })

  const versions = versionList ?? [stubVersion(app.current_version_name)]

  return (
    <SidebarItem
      isSelected={app.name === selectedApp}
      isLast={index === total - 1}
      onClick={() => {
        navigate(`/${app.name}/${app.current_version_name}`)
        closeSidebarIfMobile()
      }}
      trailing={
        <AppActionsDropdown
          appName={app.name}
          currentVersion={app.current_version_name}
          productionVersionName={app.current_version_name}
          versions={versions}
          k8sNamespace={app.k8s_namespace}
          k8sDeployment={app.k8s_deployment}
          variant="sidebar"
          sidebarRowSelected={app.name === selectedApp}
        />
      }
    >
      <div className="flex min-w-0 flex-1 flex-col items-start gap-0 text-left">
        <span>{app.name}</span>
        {app.comment ? <span className="opacity-75">{app.comment}</span> : null}
      </div>
      {app.allow_external ? (
        <AppExternalAccessBadge className="shrink-0" />
      ) : null}
    </SidebarItem>
  )
}
