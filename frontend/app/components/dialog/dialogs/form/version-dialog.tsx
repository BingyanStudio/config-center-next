"use client"

import { useEffect, useMemo, useState, type FormEvent } from "react"
import { useNavigate } from "react-router"
import { toast } from "sonner"

import {
  FormDialogContent,
  FormDialogEditGate,
  FormDialogSubmitButton,
  ResponsiveFormRoot,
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
import { Textarea } from "~/components/ui/textarea"
import {
  useCreateVersionMutation,
  useUpdateVersionMutation,
  useVersionQuery,
} from "~/hooks/use-versions"
import { formatApiErrorMessage } from "~/lib/errors/api"
import type { ApplicationVersion } from "~/types/version"

const emptyParentVersions: ApplicationVersion[] = []

type VersionDialogProps =
  | {
      mode: "create"
      appName: string
      parentVersions: ApplicationVersion[]
      open: boolean
      onOpenChange: (open: boolean) => void
    }
  | {
      mode: "edit"
      appName: string
      versionName: string
      open: boolean
      onOpenChange: (open: boolean) => void
    }

export function VersionDialog(props: VersionDialogProps) {
  const navigate = useNavigate()
  const open = props.open
  const appName = props.appName

  const [name, setName] = useState("")
  const [comment, setComment] = useState("")
  const [fromVersionId, setFromVersionId] = useState("")

  const editVersionName = props.mode === "edit" ? props.versionName : undefined
  const {
    data: detail,
    isPending: detailLoading,
    isError: detailError,
    error: detailErr,
  } = useVersionQuery(appName, editVersionName, {
    enabled: open && props.mode === "edit",
  })

  useEffect(() => {
    if (!open) return
    if (props.mode === "create") {
      setName("")
      setComment("")
      setFromVersionId("")
    }
  }, [open, props.mode])

  useEffect(() => {
    if (!open || props.mode !== "edit" || !detail) return
    setName(detail.name)
    setComment(detail.comment ?? "")
  }, [open, props.mode, detail])

  const createMutation = useCreateVersionMutation({
    onSuccess: (_, v) => {
      toast.success("版本已创建")
      props.onOpenChange(false)
      navigate(
        `/${encodeURIComponent(v.appName)}/${encodeURIComponent(v.body.name)}`
      )
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "创建失败")),
  })

  const updateMutation = useUpdateVersionMutation({
    onSuccess: (_, v) => {
      toast.success("版本已更新")
      props.onOpenChange(false)
      if (v.body.name && v.body.name !== v.versionName) {
        navigate(
          `/${encodeURIComponent(v.appName)}/${encodeURIComponent(v.body.name)}`
        )
      }
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "保存失败")),
  })

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (props.mode === "create") {
      const n = name.trim()
      if (!n) {
        toast.error("请填写版本名称")
        return
      }
      const fromVersionIdTrim =
        typeof fromVersionId === "string" ? fromVersionId.trim() : ""
      await createMutation.mutateAsync({
        appName,
        body: {
          name: n,
          comment: comment.trim() || undefined,
          from_version_id: Number(fromVersionIdTrim) || undefined,
        },
      })
      return
    }

    if (!detail) return
    const n = name.trim()
    if (!n) {
      toast.error("版本名称不能为空")
      return
    }
    const c = comment.trim()
    const body: { name?: string; comment?: string } = {}
    if (n !== detail.name) body.name = n
    if (c !== (detail.comment ?? "")) body.comment = c
    if (Object.keys(body).length === 0) {
      toast.info("没有修改")
      return
    }
    await updateMutation.mutateAsync({
      appName,
      versionName: props.versionName,
      body,
    })
  }

  const submitting = createMutation.isPending || updateMutation.isPending

  const parentVersionsForFromSelect =
    props.mode === "create" ? props.parentVersions : emptyParentVersions
  const fromVersionSelectItems = useMemo(
    () => [
      { value: null, label: "无" },
      ...parentVersionsForFromSelect.map((v) => ({
        label: v.name,
        value: String(v.id),
      })),
    ],
    [parentVersionsForFromSelect]
  )

  const title = props.mode === "create" ? "创建版本" : "编辑版本"

  return (
    <ResponsiveFormRoot
      open={open}
      onOpenChange={props.onOpenChange}
    >
      <FormDialogContent title={title}>
        <FormDialogEditGate
          showError={props.mode === "edit" && detailError}
          error={detailErr}
          errorFallback="加载版本失败"
          showLoading={props.mode === "edit" && detailLoading}
          loadingVariant="version"
        >
          <form onSubmit={(e) => void handleSubmit(e)}>
            <FieldSet>
              <FieldGroup>
                <Field>
                  <FieldLabel htmlFor="version-name">版本名称</FieldLabel>
                  <Input
                    id="version-name"
                    autoComplete="off"
                    required={props.mode === "create"}
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    disabled={submitting}
                    className=""
                  />
                </Field>
                <Field>
                  <FieldLabel htmlFor="version-comment">
                    备注
                    <span className="font-normal text-muted-foreground">
                      （选填）
                    </span>
                  </FieldLabel>
                  <Textarea
                    id="version-comment"
                    autoComplete="off"
                    value={comment}
                    onChange={(e) => setComment(e.target.value)}
                    disabled={submitting}
                    rows={3}
                    required={false}
                  />
                </Field>
                {props.mode === "create" ? (
                  <Field>
                    <FieldLabel htmlFor="version-from">基于版本</FieldLabel>
                    <Select
                      modal={false}
                      items={fromVersionSelectItems}
                      value={fromVersionId === "" ? null : fromVersionId}
                      onValueChange={(v) => {
                        if (v == null) {
                          setFromVersionId("")
                          return
                        }
                        setFromVersionId(String(v))
                      }}
                      disabled={submitting}
                    >
                      <SelectTrigger
                        id="version-from"
                        className="w-full min-w-0"
                      >
                        <SelectValue placeholder="选择父版本" />
                      </SelectTrigger>
                      <SelectContent alignItemWithTrigger={false}>
                        <SelectGroup>
                          <SelectItem value={null}>无</SelectItem>
                          {props.parentVersions.map((v) => (
                            <SelectItem key={v.id} value={String(v.id)}>
                              {v.name}
                            </SelectItem>
                          ))}
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                    <FieldDescription>
                      将复制所选版本的配置和关联 Schema。
                    </FieldDescription>
                  </Field>
                ) : null}
                <FormDialogSubmitButton
                  submitting={submitting}
                  disabled={props.mode === "edit" && (detailLoading || !detail)}
                >
                  {props.mode === "create" ? "创建" : "保存"}
                </FormDialogSubmitButton>
              </FieldGroup>
            </FieldSet>
          </form>
        </FormDialogEditGate>
      </FormDialogContent>
    </ResponsiveFormRoot>
  )
}
