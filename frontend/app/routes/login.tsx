import { type FormEvent, useState } from "react"
import { Link, useNavigate, type MetaFunction } from "react-router"
import { api } from "~/lib/api/client"
import { formatApiErrorMessage } from "~/lib/errors/api"
import { extractTokenFromLoginResponse } from "~/lib/auth/token"
import { consumeAuthReturnPath } from "~/lib/auth/return-path"
import { openSidebarAfterLogin, useAuthStore } from "~/store"
import { Button } from "~/components/ui/button"
import { Input } from "~/components/ui/input"
import { pageTitle } from "@config"

export const meta: MetaFunction = () => [{ title: pageTitle("密钥登录") }]

export default function LoginPage() {
  const navigate = useNavigate()
  const [secret, setSecret] = useState("")
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setLoading(true)
    try {
      const { data } = await api.post("/login", { secret })
      const token = extractTokenFromLoginResponse(data)
      if (!token) {
        throw new Error("后端未返回 token")
      }
      useAuthStore.getState().setAdminToken(token)
      openSidebarAfterLogin()
      navigate(consumeAuthReturnPath(), { replace: true })
    } catch (err: unknown) {
      setError(formatApiErrorMessage(err, "登录失败"))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="flex min-h-[75dvh] flex-col items-center justify-center">
      <form onSubmit={onSubmit} className="mx-auto w-full max-w-xs space-y-1">
        <h1 className="text-center text-lg font-medium">密钥登录</h1>
        <Input
          type="password"
          autoComplete="off"
          value={secret}
          onChange={(e) => setSecret(e.target.value)}
          placeholder="Client Secret"
          required
        />
        {error ? <p className="text-sm text-destructive">{error}</p> : null}
        <Button type="submit" className="w-full" disabled={loading}>
          {loading ? "登录中…" : "登录"}
        </Button>
        <p className="text-center text-sm">
          <Link
            to="/oauth"
            className="text-primary underline-offset-4 hover:underline"
          >
            使用 OIDC 登录
          </Link>
        </p>
      </form>
    </div>
  )
}
