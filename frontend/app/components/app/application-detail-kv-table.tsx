import {
  Table,
  TableBody,
  TableCaption,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "~/components/ui/table"
import { ValueSkeleton } from "~/components/ui/value-skeleton"
import {
  KvColumns,
  KvCell,
} from "~/components/layouts"
import { normalizeBool } from "~/lib/format/normalize-bool"
import type { Application } from "~/types/application"
import dayjs from "dayjs"

export interface ApplicationDetailKvTableProps {
  appName?: string
  appDetail: Application | undefined
  isPending: boolean
  variant?: "app" | "version"
  versionInView?: string | null
  tableClassName?: string
}

export function ApplicationDetailKvTable({
  appName,
  appDetail,
  isPending,
  variant = "app",
  versionInView,
  tableClassName,
}: ApplicationDetailKvTableProps) {
  const displayName = appDetail?.name ?? appName ?? "—"

  return (
    <Table className={tableClassName ?? "table-fixed"}>
      <TableCaption className="sr-only">应用信息</TableCaption>
      <KvColumns />
      <TableHeader>
        <TableRow>
          <TableHead className="align-middle">属性</TableHead>
          <TableHead className="min-w-0 align-middle">值</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow>
          <TableCell className="font-medium">应用 ID</TableCell>
          <KvCell wrap>
            {appDetail?.id ??
              (isPending ? <ValueSkeleton width="8rem" /> : "—")}
          </KvCell>
        </TableRow>
        <TableRow>
          <TableCell className="font-medium">应用名称</TableCell>
          <KvCell wrap>{displayName}</KvCell>
        </TableRow>
        <TableRow>
          <TableCell className="font-medium">生产环境版本</TableCell>
          <KvCell>
            {appDetail?.current_version_name ??
              (isPending ? <ValueSkeleton /> : "—")}
          </KvCell>
        </TableRow>
        {variant === "version" ? (
          <TableRow>
            <TableCell className="font-medium">本页查看版本</TableCell>
            <KvCell>
              {versionInView ?? "—"}
            </KvCell>
          </TableRow>
        ) : null}
        <TableRow>
          <TableCell className="font-medium">允许外部访问</TableCell>
          <KvCell>
            {appDetail ? (
              normalizeBool(appDetail.allow_external) ? (
                "是"
              ) : (
                "否"
              )
            ) : isPending ? (
              <ValueSkeleton width="2rem" />
            ) : (
              "—"
            )}
          </KvCell>
        </TableRow>
        <TableRow>
          <TableCell className="font-medium">K8s 命名空间</TableCell>
          <KvCell wrap>
            {appDetail?.k8s_namespace ?? (isPending ? <ValueSkeleton /> : "—")}
          </KvCell>
        </TableRow>
        <TableRow>
          <TableCell className="font-medium">K8s Deployment</TableCell>
          <KvCell wrap>
            {appDetail?.k8s_deployment ?? (isPending ? <ValueSkeleton /> : "—")}
          </KvCell>
        </TableRow>
        <TableRow>
          <TableCell className="font-medium">备注</TableCell>
          <KvCell wrap>
            {appDetail?.comment || (isPending ? <ValueSkeleton /> : "—")}
          </KvCell>
        </TableRow>
        <TableRow>
          <TableCell className="font-medium">创建时间</TableCell>
          <KvCell>
            {appDetail?.created_at ? (
              dayjs(appDetail.created_at).format("YYYY/MM/DD HH:mm:ss")
            ) : isPending ? (
              <ValueSkeleton width="10rem" />
            ) : (
              "—"
            )}
          </KvCell>
        </TableRow>
        <TableRow>
          <TableCell className="font-medium">更新时间</TableCell>
          <KvCell>
            {appDetail?.updated_at ? (
              dayjs(appDetail.updated_at).format("YYYY/MM/DD HH:mm:ss")
            ) : isPending ? (
              <ValueSkeleton width="10rem" />
            ) : (
              "—"
            )}
          </KvCell>
        </TableRow>
      </TableBody>
    </Table>
  )
}
