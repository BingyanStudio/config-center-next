import {
  Table,
  TableBody,
  TableCaption,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "~/components/ui/table"
import { Button } from "~/components/ui/button"
import { useCallback, useMemo, useState } from "react"
import { data, useParams, type MetaFunction } from "react-router"
import { Plus } from "lucide-react"
import { toast } from "sonner"

import { ApplicationDetailKvTable } from "~/components/app"
import { ConfigItemsDataTable } from "~/components/config/config-items-data-table"
import { ConfigItemDialog } from "~/components/dialog/dialogs/form/config-item-dialog"
import { ConfirmDialog } from "~/components/dialog/dialogs/confirm/confirm-dialog"
import {
  KvColumns,
  KvCell,
  PageRoot,
  PageBar,
  TableFrame,
  PageTableCard,
} from "~/components/layouts"
import { Spinner } from "~/components/ui/spinner"
import { ValueSkeleton } from "~/components/ui/value-skeleton"
import { useApplicationQuery } from "~/hooks/use-applications"
import { useConfigsQuery, useDeleteConfigMutation } from "~/hooks/use-configs"
import { useVersionsQuery } from "~/hooks/use-versions"
import type { ApplicationConfig } from "~/types/config"
import { formatApiErrorMessage } from "~/lib/errors/api"
import { throwIfQueryError } from "~/lib/errors/query"
import dayjs from "dayjs"
import { pageTitle } from "@config"

export const meta: MetaFunction = ({ params }) => {
  const appName = params.appName ?? ""
  const version = params.version ?? ""
  return [{ title: pageTitle(appName, version) }]
}

export default function AppVersionPage() {
  const { appName, version } = useParams<{ appName: string; version: string }>()

  const {
    data: appDetail,
    isPending,
    isError,
    error,
  } = useApplicationQuery(appName, {
    enabled: Boolean(appName),
  })

  const {
    data: versionsList,
    isPending: versionsPending,
    isError: versionsIsError,
    error: versionsErr,
  } = useVersionsQuery(appName, {
    enabled: Boolean(appName),
  })

  const versionDetail = useMemo(
    () => versionsList?.find((v) => v.name === version),
    [versionsList, version]
  )

  const resolvedForConfigs =
    appDetail?.id && versionDetail?.id
      ? { appId: appDetail.id, versionId: versionDetail.id }
      : undefined

  const {
    data: configs,
    isPending: configsPending,
    isError: configsIsError,
    error: configsErr,
  } = useConfigsQuery(appName, version, {
    enabled: Boolean(appName && version && resolvedForConfigs),
    listParams: { order: "-updated_at" },
    resolved: resolvedForConfigs,
  })

  const [createConfigOpen, setCreateConfigOpen] = useState(false)
  const [editConfigName, setEditConfigName] = useState<string | null>(null)
  const [editConfigOpen, setEditConfigOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<ApplicationConfig | null>(
    null
  )

  const deleteConfigMutation = useDeleteConfigMutation({
    onSuccess: () => {
      toast.success("配置已删除")
      setDeleteTarget(null)
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "删除失败")),
  })

  const handleEditConfig = useCallback((c: ApplicationConfig) => {
    setEditConfigName(c.name)
    setEditConfigOpen(true)
  }, [])

  const handleDeleteConfig = useCallback((c: ApplicationConfig) => {
    setDeleteTarget(c)
  }, [])

  if (
    appName &&
    version &&
    !versionsPending &&
    !versionsIsError &&
    versionsList != null &&
    versionDetail == null
  ) {
    throw data("版本不存在", { status: 404 })
  }

  throwIfQueryError(isError, error)
  throwIfQueryError(versionsIsError, versionsErr)
  throwIfQueryError(configsIsError, configsErr)

  const displayName = appDetail?.name ?? appName ?? "—"

  return (
    <PageRoot>
      <PageBar
        left={
          <>
            <h1
              className="max-w-2/3 min-w-0 shrink truncate text-base font-medium"
              title={displayName}
            >
              {displayName}
            </h1>
            {isPending ? <Spinner className="size-4 shrink-0" /> : null}
            {appDetail?.comment ? (
              <p
                className="min-w-0 flex-1 truncate text-sm text-muted-foreground"
                title={appDetail.comment}
              >
                {appDetail.comment}
              </p>
            ) : null}
          </>
        }
        right={
          <>
            <span
              className="max-w-20 truncate text-sm font-medium text-muted-foreground"
              title={version}
            >
              {version}
            </span>
          </>
        }
      />

      <TableFrame>
        <ApplicationDetailKvTable
          appName={appName}
          appDetail={appDetail}
          isPending={isPending}
          variant="version"
          versionInView={version}
        />
      </TableFrame>

      <TableFrame>
        <Table className="table-fixed">
          <TableCaption className="sr-only">版本信息</TableCaption>
          <KvColumns />
          <TableHeader>
            <TableRow>
              <TableHead className="align-middle">属性</TableHead>
              <TableHead className="min-w-0 align-middle">值</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow>
              <TableCell className="font-medium">版本 ID</TableCell>
              <KvCell>
                {versionDetail?.id ??
                  (versionsPending ? (
                    <ValueSkeleton width="8rem" />
                  ) : (
                    (version ?? "—")
                  ))}
              </KvCell>
            </TableRow>
            <TableRow>
              <TableCell className="font-medium">版本名称</TableCell>
              <KvCell>
                {versionDetail?.name ??
                  (versionsPending ? <ValueSkeleton /> : (version ?? "—"))}
              </KvCell>
            </TableRow>
            <TableRow>
              <TableCell className="font-medium">创建时间</TableCell>
              <KvCell>
                {versionDetail?.created_at ? (
                  dayjs(versionDetail.created_at).format("YYYY/MM/DD HH:mm:ss")
                ) : versionsPending ? (
                  <ValueSkeleton width="10rem" />
                ) : (
                  "—"
                )}
              </KvCell>
            </TableRow>
            <TableRow>
              <TableCell className="font-medium">更新时间</TableCell>
              <KvCell>
                {versionDetail?.updated_at ? (
                  dayjs(versionDetail.updated_at).format("YYYY/MM/DD HH:mm:ss")
                ) : versionsPending ? (
                  <ValueSkeleton width="10rem" />
                ) : (
                  "—"
                )}
              </KvCell>
            </TableRow>
            <TableRow>
              <TableCell className="font-medium">版本备注</TableCell>
              <KvCell wrap>
                {versionsPending ? (
                  <ValueSkeleton />
                ) : versionDetail ? (
                  versionDetail.comment || "—"
                ) : (
                  "—"
                )}
              </KvCell>
            </TableRow>
          </TableBody>
        </Table>
      </TableFrame>

      <PageTableCard
        toolbar={
          <>
            <div className="flex min-w-0 items-center gap-2">
              <span className="font-medium">配置项</span>
            </div>
            <Button
              variant="default"
              disabled={!appName || !version}
              onClick={() => setCreateConfigOpen(true)}
            >
              <Plus /> 新建配置项
            </Button>
          </>
        }
      >
        <ConfigItemsDataTable
          appName={appName}
          data={configs ?? []}
          isLoading={configsPending}
          onEdit={handleEditConfig}
          onDelete={handleDeleteConfig}
          emptyMessage="暂无配置项"
          showCaption={false}
        />
      </PageTableCard>

      <ConfigItemDialog
        mode="create"
        appName={appName ?? ""}
        versionName={version ?? ""}
        open={createConfigOpen}
        onOpenChange={setCreateConfigOpen}
      />
      {editConfigName ? (
        <ConfigItemDialog
          key={editConfigName}
          mode="edit"
          appName={appName ?? ""}
          versionName={version ?? ""}
          configName={editConfigName}
          open={editConfigOpen}
          onOpenChange={setEditConfigOpen}
        />
      ) : null}
      <ConfirmDialog
        open={deleteTarget !== null}
        onOpenChange={(o) => {
          if (!o) setDeleteTarget(null)
        }}
        title="删除配置项？"
        description={
          deleteTarget ? `删除「${deleteTarget.name}」后无法撤销。` : undefined
        }
        confirmLabel="删除"
        isPending={deleteConfigMutation.isPending}
        onConfirm={() => {
          if (!deleteTarget || !appName || !version) return Promise.resolve()
          return deleteConfigMutation.mutateAsync({
            appName,
            versionName: version,
            configName: deleteTarget.name,
          })
        }}
      />
    </PageRoot>
  )
}
