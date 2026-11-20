import { OidcClient, UserManager, WebStorageStateStore } from "oidc-client-ts"

import { api } from "~/lib/api/client"

interface OidcConfig {
  authority: string
  client_id: string
  redirect_uri: string
}

let instance: Promise<UserManager> | undefined

export function getUserManager(): Promise<UserManager> {
  if (!instance) {
    instance = (async () => {
      const { data: response } = await api.get<{ data?: Partial<OidcConfig> }>(
        "/login/config"
      )
      const config = response?.data
      if (
        typeof config?.authority !== "string" ||
        !config.authority.trim() ||
        typeof config.client_id !== "string" ||
        !config.client_id.trim() ||
        typeof config.redirect_uri !== "string" ||
        !config.redirect_uri.trim()
      ) {
        throw new Error("后端返回的 OIDC 配置不完整")
      }
      return new UserManager({
        authority: config.authority.trim().replace(/\/$/, ""),
        client_id: config.client_id.trim(),
        redirect_uri: config.redirect_uri.trim(),
        response_type: "code",
        scope: "openid profile",
        stateStore:
          typeof window === "undefined"
            ? undefined
            : new WebStorageStateStore({ store: window.sessionStorage }),
      })
    })().catch((error: unknown) => {
      instance = undefined
      throw error
    })
  }
  return instance
}

/** Consume the state created by signinRedirect without exchanging the code in the browser. */
export async function consumeOidcCallback(url: string) {
  const settings = (await getUserManager()).settings
  const { state, response } = await new OidcClient(
    settings
  ).readSigninResponseState(url, true)
  if (
    state.id !== response.state ||
    state.client_id !== settings.client_id ||
    state.authority !== settings.authority ||
    state.redirect_uri !== settings.redirect_uri ||
    !state.code_verifier ||
    !response.code
  ) {
    throw new Error("登录请求已失效，请重新登录")
  }
  return { code: response.code, code_verifier: state.code_verifier }
}
