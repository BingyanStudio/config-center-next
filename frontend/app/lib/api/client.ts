import axios, { type AxiosError, type InternalAxiosRequestConfig } from "axios"
import { setAuthReturnPath } from "~/lib/auth/return-path"
import { useAuthStore } from "~/store"

const apiBaseUrl = (
  import.meta.env.VITE_API_URL?.trim() || "/api"
).replace(/\/+$/, "")

export async function checkHealth() {
  const response = await fetch(`${apiBaseUrl}/health`)
  if (!response.ok) throw new Error(`Health check failed: ${response.status}`)
  return response.text()
}

export const api = axios.create({
  baseURL: apiBaseUrl,
  headers: { "Content-Type": "application/json" },
})

function isAdminLoginRequest(config: InternalAxiosRequestConfig) {
  const path = String(config.url ?? "").replace(/^https?:\/\/[^/]+/, "")
  return path.includes("/login")
}

api.interceptors.request.use((config) => {
  if (isAdminLoginRequest(config)) {
    delete config.headers.Authorization
    return config
  }
  const token = useAuthStore.getState().adminToken
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (res) => res,
  (error: AxiosError) => {
    const status = error.response?.status
    const cfg = error.config
    if (
      status === 401 &&
      cfg &&
      !isAdminLoginRequest(cfg as InternalAxiosRequestConfig)
    ) {
      useAuthStore.getState().clearAdminToken()
      if (typeof window !== "undefined") {
        const path =
          window.location.pathname.replace(/\/+$/, "") || "/"
        if (path === "/oauth" || path === "/login") {
          return Promise.reject(error)
        }
        setAuthReturnPath(path + window.location.search)
        window.location.replace(`${window.location.origin}/oauth`)
      }
    }
    return Promise.reject(error)
  }
)
