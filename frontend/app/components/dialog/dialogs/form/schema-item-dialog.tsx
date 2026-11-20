"use client"

import { useEffect, useState, type FormEvent } from "react"
import { toast } from "sonner"

import {
  FormDialogContent,
  FormDialogEditGate,
  FormDialogSubmitButton,
  ResponsiveFormRoot,
} from "~/components/dialog/layout/dialog-layout"
import { CodeEditor } from "~/components/ui/code-editor"
import {
  Field,
  FieldDescription,
  FieldGroup,
  FieldLabel,
  FieldSet,
} from "~/components/ui/field"
import { Input } from "~/components/ui/input"
import { Spinner } from "~/components/ui/spinner"
import {
  useCreateSchemaMutation,
  useSchemaQuery,
  useUpdateSchemaMutation,
} from "~/hooks/use-schemas"
import { formatApiErrorMessage } from "~/lib/errors/api"
import type { CreateSchemaBody, UpdateSchemaBody } from "~/types/schema"

type SchemaItemDialogProps =
  | {
      mode: "create"
      appName: string
      open: boolean
      onOpenChange: (open: boolean) => void
    }
  | {
      mode: "edit"
      appName: string
      schemaName: string
      open: boolean
      onOpenChange: (open: boolean) => void
    }

type FormState = {
  name: string
  value: string
  comment: string
}

function emptyForm(): FormState {
  return { name: "", value: "", comment: "" }
}

export function SchemaItemDialog(props: SchemaItemDialogProps) {
  const open = props.open
  const appName = props.appName

  const [form, setForm] = useState<FormState>(() => emptyForm())

  const editName = props.mode === "edit" ? props.schemaName : undefined
  const {
    data: detail,
    isPending: detailLoading,
    isError: detailError,
    error: detailErr,
  } = useSchemaQuery(appName, editName, {
    enabled: open && props.mode === "edit",
  })

  useEffect(() => {
    if (!open) return
    if (props.mode === "create") setForm(emptyForm())
  }, [open, props.mode])

  useEffect(() => {
    if (!open || props.mode !== "edit" || !detail) return
    setForm({
      name: detail.name,
      value: detail.value ?? "",
      comment: detail.comment ?? "",
    })
  }, [open, props.mode, detail])

  const createMutation = useCreateSchemaMutation({
    onSuccess: () => {
      toast.success("Schema 已创建")
      props.onOpenChange(false)
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "创建失败")),
  })

  const updateMutation = useUpdateSchemaMutation({
    onSuccess: () => {
      toast.success("Schema 已保存")
      props.onOpenChange(false)
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "保存失败")),
  })

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (props.mode === "create") {
      const name = form.name.trim()
      const value = form.value
      if (!name) {
        toast.error("请填写 Schema 名称")
        return
      }
      if (!value.trim()) {
        toast.error("请填写 Schema 内容（value）")
        return
      }
      const body: CreateSchemaBody = {
        name,
        value,
        ...(form.comment.trim() ? { comment: form.comment.trim() } : {}),
      }
      await createMutation.mutateAsync({ appName, body })
      return
    }

    if (!detail) return
    const body: UpdateSchemaBody = {}
    if (form.name.trim() !== detail.name) body.name = form.name.trim()
    if (form.value !== (detail.value ?? "")) body.value = form.value
    if (form.comment.trim() !== (detail.comment ?? ""))
      body.comment = form.comment.trim()
    if (Object.keys(body).length === 0) {
      toast.info("没有修改")
      return
    }
    await updateMutation.mutateAsync({
      appName,
      schemaName: props.schemaName,
      body,
    })
  }

  const submitting = createMutation.isPending || updateMutation.isPending
  const title = props.mode === "create" ? "新建 Schema" : "编辑 Schema"

  return (
    <ResponsiveFormRoot open={open} onOpenChange={props.onOpenChange}>
      <FormDialogContent
        title={title}
      >
        <FormDialogEditGate
          showError={props.mode === "edit" && detailError}
          error={detailErr}
          errorFallback="加载 Schema 失败"
          showLoading={props.mode === "edit" && detailLoading}
          loadingVariant="schema"
        >
          <form onSubmit={(e) => void handleSubmit(e)}>
            <FieldSet>
              <FieldGroup>
                <Field>
                  <FieldLabel htmlFor="schema-name">名称</FieldLabel>
                  <Input
                    id="schema-name"
                    autoComplete="off"
                    value={form.name}
                    onChange={(e) =>
                      setForm((f) => ({ ...f, name: e.target.value }))
                    }
                    disabled={submitting}
                    className=""
                    required={props.mode === "create"}
                  />
                </Field>
                <Field>
                  <FieldLabel htmlFor="schema-value">内容（value）</FieldLabel>
                  <CodeEditor
                    value={form.value}
                    onChange={(value) => setForm((f) => ({ ...f, value }))}
                    language="json"
                    disabled={submitting}
                    height={280}
                    className="text-sm"
                  />
                  <FieldDescription>
                    须为有效的 JSON。
                  </FieldDescription>
                </Field>
                <Field>
                  <FieldLabel htmlFor="schema-comment">
                    备注
                    <span className="font-normal text-muted-foreground">
                      （选填）
                    </span>
                  </FieldLabel>
                  <Input
                    id="schema-comment"
                    autoComplete="off"
                    value={form.comment}
                    onChange={(e) =>
                      setForm((f) => ({ ...f, comment: e.target.value }))
                    }
                    disabled={submitting}
                    required={false}
                  />
                </Field>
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
