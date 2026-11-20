"use client"

import { useEffect, useMemo, useState, type FormEvent } from "react"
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
import { CodeEditor } from "~/components/ui/code-editor"
import {
  useConfigQuery,
  useCreateConfigMutation,
  useUpdateConfigMutation,
} from "~/hooks/use-configs"
import { useSchemasQuery } from "~/hooks/use-schemas"
import { formatApiErrorMessage } from "~/lib/errors/api"
import {
  CONFIG_VALUE_TYPES,
  type ConfigValueType,
  type CreateConfigBody,
  type UpdateConfigBody,
} from "~/types/config"

type ConfigItemDialogProps =
  | {
      mode: "create"
      appName: string
      versionName: string
      open: boolean
      onOpenChange: (open: boolean) => void
    }
  | {
      mode: "edit"
      appName: string
      versionName: string
      configName: string
      open: boolean
      onOpenChange: (open: boolean) => void
    }

const CONFIG_TYPE_ITEMS = CONFIG_VALUE_TYPES.map((v) => ({
  label: v,
  value: v,
}))

const SCHEMA_SELECT_NONE = "__none__"

type ConfigFormState = {
  name: string
  type: ConfigValueType
  comment: string
  value: string
  schema_name: string
  schema_id: number
}

function normalizeConfigType(t: string): ConfigValueType {
  return (CONFIG_VALUE_TYPES as readonly string[]).includes(t)
    ? (t as ConfigValueType)
    : "str"
}

function emptyCreate(): ConfigFormState {
  return {
    name: "",
    type: "str",
    comment: "",
    value: "",
    schema_name: "",
    schema_id: 0,
  }
}

function getEditorLanguage(type: ConfigValueType): string {
  switch (type) {
    case "json":
      return "json"
    case "yaml":
      return "yaml"
    case "toml":
      return "toml"
    default:
      return "plaintext"
  }
}

export function ConfigItemDialog(props: ConfigItemDialogProps) {
  const open = props.open
  const appName = props.appName
  const versionName = props.versionName

  const [form, setForm] = useState<ConfigFormState>(() => emptyCreate())

  const editConfigName = props.mode === "edit" ? props.configName : undefined
  const {
    data: detail,
    isPending: detailLoading,
    isError: detailError,
    error: detailErr,
  } = useConfigQuery(appName, versionName, editConfigName, {
    enabled: open && props.mode === "edit",
  })

  const {
    data: schemas = [],
    isPending: schemasLoading,
    isError: schemasError,
  } = useSchemasQuery(appName, {
    enabled: open,
    listParams: { order: "name" },
  })

  const schemaSelectItems = useMemo(() => {
    const apiNames = new Set(schemas.map((s) => s.name))
    const sorted = [...schemas.map((s) => s.name)].sort((a, b) =>
      a.localeCompare(b)
    )
    if (form.schema_name && !apiNames.has(form.schema_name)) {
      sorted.push(form.schema_name)
    }
    const items: { label: string; value: string }[] = [
      { label: "不使用 Schema", value: SCHEMA_SELECT_NONE },
      ...sorted.map((name) => ({
        label: apiNames.has(name) ? name : `${name}（已不存在）`,
        value: name,
      })),
    ]
    return items
  }, [schemas, form.schema_name])

  const schemaSelectValue = form.schema_name
    ? form.schema_name
    : SCHEMA_SELECT_NONE

  useEffect(() => {
    if (!open) return
    if (props.mode === "create") {
      setForm(emptyCreate())
    }
  }, [open, props.mode])

  useEffect(() => {
    if (!open || props.mode !== "edit" || !detail) return
    setForm({
      name: detail.name,
      value: detail.value ?? "",
      type: normalizeConfigType(detail.type),
      schema_name: detail.schema_name ?? "",
      schema_id: detail.schema_id ?? 0,
      comment: detail.comment ?? "",
    })
  }, [open, props.mode, detail])

  const createMutation = useCreateConfigMutation({
    onSuccess: () => {
      toast.success("配置已创建")
      props.onOpenChange(false)
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "创建失败")),
  })

  const updateMutation = useUpdateConfigMutation({
    onSuccess: () => {
      toast.success("配置已保存")
      props.onOpenChange(false)
    },
    onError: (e) => toast.error(formatApiErrorMessage(e, "保存失败")),
  })

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (props.mode === "create") {
      const name = form.name.trim()
      if (!name) {
        toast.error("请填写配置名称")
        return
      }
      const body: CreateConfigBody = {
        name,
        type: form.type,
      }
      const commentTrim = form.comment.trim()
      if (commentTrim) body.comment = commentTrim
      const v = form.value
      if (v.trim()) body.value = v
      if (form.schema_id) body.schema_id = form.schema_id
      await createMutation.mutateAsync({
        appName,
        versionName,
        body,
      })
      return
    }

    if (!detail) return
    const body: UpdateConfigBody = {}
    if (form.name.trim() !== detail.name) body.name = form.name.trim()
    if (form.value !== (detail.value ?? "")) body.value = form.value
    if (form.type !== normalizeConfigType(detail.type)) body.type = form.type
    if (form.schema_id !== (detail.schema_id ?? 0))
      body.schema_id = form.schema_id || null
    if (form.comment.trim() !== (detail.comment ?? ""))
      body.comment = form.comment.trim()
    if (Object.keys(body).length === 0) {
      toast.info("没有修改")
      return
    }
    await updateMutation.mutateAsync({
      appName,
      versionName,
      configName: props.configName,
      body,
    })
  }

  const submitting = createMutation.isPending || updateMutation.isPending
  const title = props.mode === "create" ? "新建配置项" : "编辑配置项"

  return (
    <ResponsiveFormRoot open={open} onOpenChange={props.onOpenChange}>
      <FormDialogContent
        title={title}
        description={
          props.mode === "create"
            ? "名称和类型必填。"
            : undefined
        }
      >
        <FormDialogEditGate
          showError={props.mode === "edit" && detailError}
          error={detailErr}
          errorFallback="加载配置失败"
          showLoading={props.mode === "edit" && detailLoading}
          loadingVariant="config"
        >
          <form onSubmit={(e) => void handleSubmit(e)}>
            <FieldSet>
              <FieldGroup>
                <Field>
                  <FieldLabel htmlFor="cfg-name">名称</FieldLabel>
                  <Input
                    id="cfg-name"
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
                  <FieldLabel htmlFor="cfg-type">类型</FieldLabel>
                  <Select
                    items={CONFIG_TYPE_ITEMS}
                    value={form.type}
                    onValueChange={(v) => {
                      if (v != null)
                        setForm((f) => ({
                          ...f,
                          type: v as ConfigValueType,
                        }))
                    }}
                    disabled={submitting}
                  >
                    <SelectTrigger id="cfg-type" className="w-full min-w-0">
                      <SelectValue placeholder="选择类型" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        {CONFIG_TYPE_ITEMS.map((item) => (
                          <SelectItem key={item.value} value={item.value}>
                            {item.label}
                          </SelectItem>
                        ))}
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <FieldDescription>
                    请选择与值相符的类型。
                  </FieldDescription>
                </Field>
                <Field>
                  <FieldLabel htmlFor="cfg-comment">
                    备注
                    <span className="font-normal text-muted-foreground">
                      （选填）
                    </span>
                  </FieldLabel>
                  <Input
                    id="cfg-comment"
                    autoComplete="off"
                    value={form.comment}
                    onChange={(e) =>
                      setForm((f) => ({ ...f, comment: e.target.value }))
                    }
                    disabled={submitting}
                    required={false}
                  />
                </Field>
                <Field>
                  <FieldLabel htmlFor="cfg-schema">Schema</FieldLabel>
                  {schemasError ? (
                    <p className="text-sm text-destructive">
                      无法加载 Schema 列表
                    </p>
                  ) : null}
                  <Select
                    items={schemaSelectItems}
                    value={schemaSelectValue}
                    onValueChange={(v) => {
                      if (v == null) return
                      const selectedSchema = schemas.find((s) => s.name === v)
                      setForm((f) => ({
                        ...f,
                        schema_name: v === SCHEMA_SELECT_NONE ? "" : v,
                        schema_id: v === SCHEMA_SELECT_NONE ? 0 : (selectedSchema?.id ?? 0),
                      }))
                    }}
                    disabled={submitting || schemasLoading}
                  >
                    <SelectTrigger id="cfg-schema" className="w-full min-w-0">
                      <SelectValue
                        placeholder={
                          schemasLoading ? "加载 Schema…" : "选择 Schema"
                        }
                      />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        {schemaSelectItems.map((item) => (
                          <SelectItem key={item.value} value={item.value}>
                            {item.label}
                          </SelectItem>
                        ))}
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <FieldDescription>
                    关联 Schema 以校验配置。
                  </FieldDescription>
                </Field>
                <Field>
                  <FieldLabel htmlFor="cfg-value">值</FieldLabel>
                  <CodeEditor
                    value={form.value}
                    onChange={(value) => setForm((f) => ({ ...f, value }))}
                    language={getEditorLanguage(form.type)}
                    disabled={submitting}
                    height={240}
                  />
                  <FieldDescription>
                    可留空，请填写与类型相符的值。
                  </FieldDescription>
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
