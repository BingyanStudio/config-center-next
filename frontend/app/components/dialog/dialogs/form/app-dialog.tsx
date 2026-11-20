"use client"

import { useEffect, useMemo, useState } from "react"
import { useLocation, useNavigate } from "react-router"

import { Plus } from "lucide-react"
import { toast } from "sonner"

import { Button } from "~/components/ui/button"
import { Checkbox } from "~/components/ui/checkbox"
import {
  DialogLoadingSkeleton,
  FormDialogContent,
  FormDialogEditGate,
  FormDialogSubmitButton,
  ResponsiveFormRoot,
  ResponsiveFormTrigger,
} from "~/components/dialog/layout/dialog-layout"
import {
  Field,
  FieldDescription,
  FieldGroup,
  FieldLabel,
  FieldSet,
} from "~/components/ui/field"
import { Input } from "~/components/ui/input"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "~/components/ui/select"
import { formatApiErrorMessage } from "~/lib/errors/api"
import { normalizeBool } from "~/lib/format/normalize-bool"
import {
  useApplicationQuery,
  useCreateApplicationMutation,
  useUpdateApplicationMutation,
} from "~/hooks/use-applications"
import { useVersionsQuery } from "~/hooks/use-versions"
import { buildVersionSelectItems } from "~/lib/format/version-select-items"

export type AppDialogProps =
  | ({ type: "create" } & (
      | { trigger?: never; open?: never; onOpenChange?: never }
      | { trigger: null; open: boolean; onOpenChange: (open: boolean) => void }
    ))
  | ({
      type: "edit"
      appName: string
    } & (
      | { trigger?: React.ReactNode; open?: never; onOpenChange?: never }
      | {
          trigger: null
          open: boolean
          onOpenChange: (open: boolean) => void
        }
    ))

function emptyCreateForm() {
  return {
    name: "",
    default_version_name: "v0",
    allow_external: false,
    comment: "",
    k8s_namespace: "",
    k8s_deployment: "",
  }
}

export default function AppDialog(props: AppDialogProps) {
  const navigate = useNavigate()
  const location = useLocation()
  const [uncontrolledOpen, setUncontrolledOpen] = useState(false)
  const isHeadless = props.trigger === null
  const open = isHeadless ? (props as { open: boolean }).open : uncontrolledOpen
  const setOpen = isHeadless
    ? (props as { onOpenChange: (o: boolean) => void }).onOpenChange
    : setUncontrolledOpen
  const [name, setName] = useState("")
  const [versionName, setVersionName] = useState("v0")
  const [allowExternal, setAllowExternal] = useState(false)
  const [comment, setComment] = useState("")
  const [k8sNamespace, setK8sNamespace] = useState("")
  const [k8sDeployment, setK8sDeployment] = useState("")

  const appNameForEdit = props.type === "edit" ? props.appName : undefined
  const {
    data: appDetail,
    isPending: detailLoading,
    isError: detailError,
    error: detailErr,
  } = useApplicationQuery(appNameForEdit, {
    enabled: open && props.type === "edit",
  })

  const { data: versionsList, isPending: versionsLoading } = useVersionsQuery(
    appNameForEdit,
    { enabled: open && props.type === "edit" && Boolean(appNameForEdit) }
  )

  const productionVersionItems = useMemo(
    () =>
      buildVersionSelectItems(
        versionsList ?? [],
        appDetail?.current_version_name
      ),
    [versionsList, appDetail?.current_version_name]
  )

  useEffect(() => {
    if (!open) return
    if (props.type === "create") {
      const f = emptyCreateForm()
      setName(f.name)
      setVersionName(f.default_version_name)
      setAllowExternal(f.allow_external)
      setComment(f.comment)
      setK8sNamespace(f.k8s_namespace)
      setK8sDeployment(f.k8s_deployment)
    }
  }, [open, props.type])

  useEffect(() => {
    if (!open || props.type !== "edit" || !appDetail) return
    setName(appDetail.name)
    setVersionName(appDetail.current_version_name)
    setAllowExternal(normalizeBool(appDetail.allow_external))
    setComment(appDetail.comment ?? "")
    setK8sNamespace(appDetail.k8s_namespace ?? "")
    setK8sDeployment(appDetail.k8s_deployment ?? "")
  }, [open, props.type, appDetail])

  const createMutation = useCreateApplicationMutation({
    onSuccess: () => {
      toast.success("应用已创建")
      setOpen(false)
    },
    onError: (e) => {
      toast.error(formatApiErrorMessage(e, "创建失败"))
    },
  })

  const updateMutation = useUpdateApplicationMutation({
    onSuccess: (_, vars) => {
      toast.success("已保存")
      setOpen(false)
      const oldName = vars.appName
      const nextName = vars.body.name?.trim()
      if (!nextName || nextName === oldName) return

      const oldSeg = `/${encodeURIComponent(oldName)}`
      if (
        location.pathname === oldSeg ||
        location.pathname.startsWith(`${oldSeg}/`)
      ) {
        const nextSeg = `/${encodeURIComponent(nextName)}`
        const nextPath = `${nextSeg}${location.pathname.slice(oldSeg.length)}`
        navigate(`${nextPath}${location.search}`, { replace: true })
      }
    },
    onError: (e) => {
      toast.error(formatApiErrorMessage(e, "保存失败"))
    },
  })

  const submitting = createMutation.isPending || updateMutation.isPending

  function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (props.type === "create") {
      const n = name.trim()
      const v = versionName.trim()
      if (!n || !v) {
        toast.error("请填写应用名称与默认版本名称")
        return
      }
      createMutation.mutate({
        name: n,
        default_version_name: v,
        allow_external: normalizeBool(allowExternal),
        comment: comment.trim() || undefined,
        k8s_namespace: k8sNamespace.trim() || undefined,
        k8s_deployment: k8sDeployment.trim() || undefined,
      })
      return
    }
    const originalName = props.appName
    updateMutation.mutate({
      appName: originalName,
      body: {
        name: name.trim() || undefined,
        current_version_id: versionsList?.find((v) => v.name === versionName)
          ?.id,
        allow_external: normalizeBool(allowExternal),
        comment: comment.trim() || null,
        k8s_namespace: k8sNamespace.trim() || null,
        k8s_deployment: k8sDeployment.trim() || null,
      },
    })
  }

  const showEditLoader = props.type === "edit" && open && detailLoading
  const showEditError = props.type === "edit" && open && detailError

  const editTriggerContent =
    props.type === "edit"
      ? props.trigger === null
        ? null
        : (props.trigger ?? <span>编辑应用</span>)
      : null

  return (
    <ResponsiveFormRoot open={open} onOpenChange={setOpen}>
      {props.type === "create" && !isHeadless ? (
        <ResponsiveFormTrigger
          render={<Button variant="default" className="w-full" />}
        >
          <Plus size={24} />
          <span>创建新应用</span>
        </ResponsiveFormTrigger>
      ) : props.type === "edit" && editTriggerContent !== null ? (
        <ResponsiveFormTrigger render={<Button variant="default" />}>
          {editTriggerContent}
        </ResponsiveFormTrigger>
      ) : null}
      <FormDialogContent
        title={props.type === "create" ? "创建新应用" : "编辑应用"}
        description={
          props.type === "create" ? "填写新应用信息" : "修改应用信息"
        }
        descriptionClassName="sr-only"
      >
        <FormDialogEditGate
          showError={Boolean(showEditError)}
          error={detailErr}
          errorFallback="加载应用失败"
          showLoading={Boolean(showEditLoader)}
          errorClassName="text-center"
          loadingVariant="application"
        >
          <form onSubmit={onSubmit}>
            <FieldSet>
              <FieldGroup className="gap-3">
                <Field>
                  <FieldLabel htmlFor="app-name">应用名称</FieldLabel>
                  <Input
                    id="app-name"
                    name="name"
                    autoComplete="off"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    required
                    disabled={submitting}
                  />
                </Field>
                {props.type === "create" ? (
                  <Field>
                    <FieldLabel htmlFor="app-version-name">
                      默认版本名称
                    </FieldLabel>
                    <Input
                      id="app-version-name"
                      name="version"
                      autoComplete="off"
                      value={versionName}
                      onChange={(e) => setVersionName(e.target.value)}
                      required
                      disabled={submitting}
                    />
                    <FieldDescription>例如 v0</FieldDescription>
                  </Field>
                ) : (
                  <Field>
                    <FieldLabel htmlFor="app-production-version">
                      当前生产版本
                    </FieldLabel>
                    {versionsLoading ? (
                      <DialogLoadingSkeleton
                        variant="select"
                        label="正在加载版本列表"
                      />
                    ) : (
                      <Select
                        items={productionVersionItems}
                        value={versionName}
                        onValueChange={(v) => {
                          if (v != null) setVersionName(v)
                        }}
                        disabled={
                          submitting || productionVersionItems.length === 0
                        }
                      >
                        <SelectTrigger
                          id="app-production-version"
                          className="w-full min-w-0"
                        >
                          <SelectValue
                            placeholder={
                              productionVersionItems.length === 0
                                ? "暂无版本"
                                : "选择生产版本"
                            }
                          />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectGroup>
                            {productionVersionItems.map((it) => (
                              <SelectItem key={it.value} value={it.value}>
                                {it.label}
                              </SelectItem>
                            ))}
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                    )}
                  </Field>
                )}
                <Field orientation="horizontal" className="items-center gap-2">
                  <Checkbox
                    id="allow-external"
                    checked={normalizeBool(allowExternal)}
                    onCheckedChange={(checked) =>
                      setAllowExternal(Boolean(checked))
                    }
                    disabled={submitting}
                  />
                  <FieldLabel htmlFor="allow-external" className="font-normal">
                    允许外部读取
                  </FieldLabel>
                  <FieldDescription className="ml-6">
                    开启后可公开读取
                  </FieldDescription>
                </Field>
                <Field>
                  <FieldLabel htmlFor="comment">
                    备注
                    <span className="font-normal text-muted-foreground">
                      （选填）
                    </span>
                  </FieldLabel>
                  <Input
                    id="comment"
                    name="comment"
                    autoComplete="off"
                    value={comment}
                    onChange={(e) => setComment(e.target.value)}
                    disabled={submitting}
                    required={false}
                  />
                </Field>
                <Field>
                  <FieldLabel htmlFor="k8s-namespace">
                    K8s 命名空间
                    <span className="font-normal text-muted-foreground">
                      （选填）
                    </span>
                  </FieldLabel>
                  <Input
                    id="k8s-namespace"
                    name="k8s_namespace"
                    autoComplete="off"
                    value={k8sNamespace}
                    onChange={(e) => setK8sNamespace(e.target.value)}
                    disabled={submitting}
                    className="text-sm"
                  />
                </Field>
                <Field>
                  <FieldLabel htmlFor="k8s-deployment">
                    K8s Deployment
                    <span className="font-normal text-muted-foreground">
                      （选填）
                    </span>
                  </FieldLabel>
                  <Input
                    id="k8s-deployment"
                    name="k8s_deployment"
                    autoComplete="off"
                    value={k8sDeployment}
                    onChange={(e) => setK8sDeployment(e.target.value)}
                    disabled={submitting}
                    className="text-sm"
                  />
                </Field>
                <FormDialogSubmitButton submitting={submitting}>
                  {props.type === "create" ? "创建新应用" : "保存更改"}
                </FormDialogSubmitButton>
              </FieldGroup>
            </FieldSet>
          </form>
        </FormDialogEditGate>
      </FormDialogContent>
    </ResponsiveFormRoot>
  )
}
