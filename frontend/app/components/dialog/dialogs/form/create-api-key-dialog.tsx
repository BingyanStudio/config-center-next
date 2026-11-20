import { useEffect, useId, useRef, useState, type FormEvent } from "react"
import { useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import {
  FormDialogContent,
  FormDialogSubmitButton,
  ResponsiveFormRoot,
} from "~/components/dialog/layout/dialog-layout"
import { Button } from "~/components/ui/button"
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "~/components/ui/field"
import { Input } from "~/components/ui/input"
import { userApiKeyQueryKey } from "~/hooks/use-user-api-keys"
import { createUserApiKey } from "~/lib/api/user-api-keys"
import { formatApiErrorMessage } from "~/lib/errors/api"
import type { CreatedUserApiKey, UserApiKey } from "~/types/user-api-key"

// Keep the root mounted for exit animations; clear the one-time secret on close.
export function CreateApiKeyDialog({
  open,
  onOpenChange,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const qc = useQueryClient()
  const nameId = useId()
  const busy = useRef(false)
  const [name, setName] = useState("")
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [created, setCreated] = useState<CreatedUserApiKey | null>(null)
  const trimmedName = name.trim()
  const nameLength = Array.from(trimmedName).length
  const invalidName = nameLength > 256

  useEffect(() => {
    if (open) {
      setName("")
      setError(null)
      setCreated(null)
    } else {
      // Keep the success layout during exit, but discard the secret immediately.
      setCreated((previous) =>
        previous?.key ? { ...previous, key: "" } : previous
      )
    }
  }, [open])

  function close() {
    if (!busy.current) onOpenChange(false)
  }

  async function create(event: FormEvent) {
    event.preventDefault()
    if (!open || busy.current || nameLength < 1 || invalidName) return
    busy.current = true
    setPending(true)
    setError(null)
    try {
      // No automatic retries: a lost response must not create a second key.
      const result = await createUserApiKey(trimmedName)
      setCreated(result)
      setName("")
      const metadata: UserApiKey = {
        id: result.id,
        name: result.name,
        created_at: result.created_at,
      }
      await qc.cancelQueries({ queryKey: userApiKeyQueryKey })
      qc.setQueryData<UserApiKey[]>(userApiKeyQueryKey, (previous) =>
        [
          metadata,
          ...(previous ?? []).filter((key) => key.id !== metadata.id),
        ].sort((a, b) => b.id - a.id)
      )
      void qc.invalidateQueries({ queryKey: userApiKeyQueryKey })
    } catch (err) {
      setError(
        `${formatApiErrorMessage(err, "创建失败")}。若请求结果不确定，请先刷新列表再重试。`
      )
      void qc.invalidateQueries({ queryKey: userApiKeyQueryKey })
    } finally {
      busy.current = false
      setPending(false)
    }
  }

  async function copyKey() {
    if (!open || !created?.key) return
    try {
      await navigator.clipboard.writeText(created.key)
      toast.success("API Key 已复制，请妥善保存")
    } catch {
      toast.error("复制失败，请手动选中并复制完整 API Key")
    }
  }

  return (
    <ResponsiveFormRoot
      open={open}
      onOpenChange={(nextOpen) => {
        if (!busy.current) onOpenChange(nextOpen)
      }}
    >
      <FormDialogContent
        title={created ? "创建成功，请立即保存" : "新增 API Key"}
        description={
          created
            ? "完整 key 仅显示一次，请立即保存。"
            : undefined
        }
      >
        {created ? (
          <div className="flex flex-col gap-4">
            <Field>
              <FieldLabel htmlFor={`${nameId}-secret`}>完整 API Key</FieldLabel>
              <Input
                id={`${nameId}-secret`}
                readOnly
                value={created.key}
                className="font-mono"
                autoComplete="off"
                spellCheck={false}
                onFocus={(event) => event.currentTarget.select()}
              />
            </Field>
            <div className="flex flex-col gap-1">
              <Button onClick={copyKey}>复制完整 key</Button>
              <Button variant="outline" onClick={close}>
                我已保存
              </Button>
            </div>
          </div>
        ) : (
          <form onSubmit={create} className="flex flex-col gap-4">
            <FieldGroup>
              <Field data-invalid={invalidName || Boolean(error) || undefined}>
                <FieldLabel htmlFor={nameId}>名称</FieldLabel>
                <Input
                  id={nameId}
                  value={name}
                  disabled={pending}
                  autoComplete="off"
                  placeholder="例如：本地开发工具"
                  aria-invalid={invalidName || undefined}
                  aria-describedby={`${nameId}-hint`}
                  onChange={(event) => setName(event.target.value)}
                />
                <FieldDescription id={`${nameId}-hint`}>
                  1–256 个字符。
                </FieldDescription>
                {invalidName ? (
                  <FieldError>名称不能超过 256 个字符</FieldError>
                ) : null}
                {error ? <FieldError>{error}</FieldError> : null}
              </Field>
            </FieldGroup>
            <div className="flex flex-row gap-2">
              <FormDialogSubmitButton
                submitting={pending}
                pendingLabel="新增中…"
                disabled={nameLength < 1 || invalidName}
                className="min-w-0 flex-1"
              >
                新增 API Key
              </FormDialogSubmitButton>
              <Button variant="outline" disabled={pending} onClick={close} className="min-w-0 flex-1">
                取消
              </Button>
            </div>
          </form>
        )}
      </FormDialogContent>
    </ResponsiveFormRoot>
  )
}
