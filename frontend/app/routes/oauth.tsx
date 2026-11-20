import { useEffect, useState } from "react"
import { Link, useNavigate, type MetaFunction } from "react-router"
import { api } from "~/lib/api/client"
import { formatApiErrorMessage } from "~/lib/errors/api"
import { extractTokenFromLoginResponse } from "~/lib/auth/token"
import {
  clearSessionRefreshRequest,
  consumeAuthReturnPath,
  isSessionRefreshRequested,
  requestSessionRefresh,
} from "~/lib/auth/return-path"
import { queryClient } from "~/lib/query-client"
import { openSidebarAfterLogin, useAuthStore } from "~/store"
import { consumeOidcCallback, getUserManager } from "~/lib/auth/oidc"
import { Button, buttonVariants } from "~/components/ui/button"
import { cn } from "~/lib/utils"
import { Spinner } from "~/components/ui/spinner"
import { toast } from "sonner"
import { pageTitle } from "@config"

let codeExchangeInFlight = false
let redirectInFlight = false

export const meta: MetaFunction = () => [{ title: pageTitle("OIDC 登录") }]

const OIDC_ERROR_HINTS: Record<string, string> = {
  access_denied: "已取消授权或当前账号无权限",
  invalid_client: "客户端未注册或 client_id 无效",
  invalid_request: "授权请求无效，请检查回调地址等配置",
  server_error: "身份服务暂时不可用",
}

function describeOidcError(code: string, desc: string | null) {
  const h = OIDC_ERROR_HINTS[code]
  return desc ? `${h ?? code}（${desc}）` : (h ?? code)
}

function startOidcRedirect(
  setError: (m: string | null) => void,
  setStatus: (m: string) => void
) {
  if (redirectInFlight) return
  redirectInFlight = true
  setError(null)
  setStatus("跳转登录…")
  void getUserManager()
    .then((manager) => manager.signinRedirect())
    .catch((e: unknown) => {
      redirectInFlight = false
      clearSessionRefreshRequest()
      setError(formatApiErrorMessage(e, "无法打开登录页"))
      setStatus("")
    })
}

export default function OauthPage() {
  const navigate = useNavigate()
  const [error, setError] = useState<string | null>(null)
  const [status, setStatus] = useState("正在处理…")
  const [refreshing] = useState(isSessionRefreshRequested)

  useEffect(() => {
    function handlePageShow(event: PageTransitionEvent) {
      if (!event.persisted || !redirectInFlight) return
      redirectInFlight = false
      setStatus("")
      setError("登录跳转已中断，请重试")
    }

    window.addEventListener("pageshow", handlePageShow)
    return () => window.removeEventListener("pageshow", handlePageShow)
  }, [])

  useEffect(() => {
    const params = new URLSearchParams(window.location.search)
    const oidcErr = params.get("error")
    if (oidcErr) {
      clearSessionRefreshRequest()
      setError(describeOidcError(oidcErr, params.get("error_description")))
      setStatus("")
      return
    }

    const code = params.get("code")
    if (!code) {
      startOidcRedirect(setError, setStatus)
      return
    }

    if (codeExchangeInFlight) return
    codeExchangeInFlight = true
    setStatus(refreshing ? "正在刷新会话…" : "换取登录令牌…")

    void (async () => {
      try {
        const callback = await consumeOidcCallback(window.location.href)
        window.history.replaceState(null, "", window.location.pathname)
        const { data } = await api.post("/login", callback)
        const token = extractTokenFromLoginResponse(data)
        if (!token) {
          throw new Error("后端未返回 token")
        }
        queryClient.clear()
        useAuthStore.getState().setAdminToken(token)
        clearSessionRefreshRequest()
        openSidebarAfterLogin()
        window.history.replaceState(
          null,
          "",
          `${window.location.origin}${window.location.pathname}`
        )
        codeExchangeInFlight = false
        toast.success(refreshing ? "会话已刷新" : "登录成功")
        navigate(consumeAuthReturnPath(), { replace: true })
      } catch (e: unknown) {
        window.history.replaceState(null, "", window.location.pathname)
        if (!refreshing) useAuthStore.getState().clearAdminToken()
        clearSessionRefreshRequest()
        codeExchangeInFlight = false
        setError(
          formatApiErrorMessage(e, refreshing ? "刷新会话失败" : "登录失败")
        )
        toast.error(refreshing ? "刷新会话失败" : "登录失败")
        setStatus("")
      }
    })()
  }, [navigate, refreshing])

  return (
    <div className="flex min-h-[75dvh] flex-col items-center justify-center gap-4">
      {status ? (
        <>
          <Spinner className="size-6" />
          <p className="text-sm text-muted-foreground">{status}</p>
        </>
      ) : null}
      {error ? (
        <div className="mx-auto w-full max-w-xs text-center">
          <p className="text-lg font-medium text-destructive">{error}</p>

          <div className="mt-4 flex flex-col justify-center gap-2">
            <Button
              type="button"
              onClick={() => {
                try {
                  if (refreshing) requestSessionRefresh()
                  startOidcRedirect(setError, setStatus)
                } catch (e) {
                  setError(formatApiErrorMessage(e, "无法重新认证"))
                }
              }}
            >
              重试
            </Button>
            {refreshing ? (
              <Button
                variant="outline"
                onClick={() =>
                  navigate(consumeAuthReturnPath(), { replace: true })
                }
              >
                返回原页面
              </Button>
            ) : null}
            <Link
              to="/login"
              className={cn(buttonVariants({ variant: "outline" }))}
            >
              密钥登录
            </Link>
          </div>
        </div>
      ) : null}
    </div>
  )
}
