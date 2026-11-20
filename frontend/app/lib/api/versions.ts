import { api } from "~/lib/api/client"
import { unwrapAdminData } from "~/lib/api/admin"
import { fetchApplicationByName } from "~/lib/api/applications"
import type {
  ApplicationVersion,
  CreateVersionBody,
  UpdateVersionBody,
} from "~/types/version"

function appPathSegment(appName: string): string {
  return encodeURIComponent(appName)
}

function versionPathSegment(versionName: string): string {
  return encodeURIComponent(versionName)
}

function stripUndefined<T extends Record<string, unknown>>(obj: T): T {
  return Object.fromEntries(
    Object.entries(obj).filter(([, v]) => v !== undefined)
  ) as T
}

export type FetchVersionsByAppIdParams = {
  name?: string
  order?: "name" | "-name" | "created_at" | "-created_at" | "updated_at" | "-updated_at" | string
  offset?: number
  limit?: number
}

const versionsByAppIdInFlight = new Map<
  string,
  Promise<ApplicationVersion[]>
>()

/** 同一应用 id 的并发版本列表请求合并为单次 HTTP */
export async function fetchVersionsByAppId(
  appId: string,
  params?: FetchVersionsByAppIdParams
): Promise<ApplicationVersion[]> {
  if (params && Object.keys(params).length > 0) {
    const { data } = await api.get<unknown>(
      `/admin/applications/${appPathSegment(appId)}/versions`,
      { params: stripUndefined({ ...params } as Record<string, unknown>) }
    )
    return unwrapAdminData<ApplicationVersion[]>(data)
  }

  const pending = versionsByAppIdInFlight.get(appId)
  if (pending) return pending

  const request = (async () => {
    const { data } = await api.get<unknown>(
      `/admin/applications/${appPathSegment(appId)}/versions`
    )
    return unwrapAdminData<ApplicationVersion[]>(data)
  })()

  versionsByAppIdInFlight.set(appId, request)
  try {
    return await request
  } finally {
    versionsByAppIdInFlight.delete(appId)
  }
}

export async function resolveAppAndVersion(
  appName: string,
  versionName: string
): Promise<{ appId: string; version: ApplicationVersion }> {
  const app = await fetchApplicationByName(appName)
  const versions = await fetchVersionsByAppId(app.id, {
    name: versionName,
  })
  const version = versions.find((v) => v.name === versionName)
  if (!version) throw new Error(`版本不存在: ${versionName}`)
  return { appId: app.id, version }
}

/** GET /admin/applications/{app_name}/versions */
export async function fetchVersions(
  appName: string,
  params?: FetchVersionsByAppIdParams
): Promise<ApplicationVersion[]> {
  const app = await fetchApplicationByName(appName)
  return fetchVersionsByAppId(app.id, params ?? { order: "name" })
}

/** POST /admin/applications/{app_name}/versions */
export async function createVersion(
  appName: string,
  body: CreateVersionBody
): Promise<void> {
  const app = await fetchApplicationByName(appName)
  const { data } = await api.post<unknown>(
    `/admin/applications/${appPathSegment(app.id)}/versions`,
    stripUndefined({ ...body } as Record<string, unknown>)
  )
  unwrapAdminData<null>(data)
}

/** GET /admin/applications/{app_name}/versions/{version_name} */
export async function fetchVersion(
  appName: string,
  versionName: string
): Promise<ApplicationVersion> {
  const { version } = await resolveAppAndVersion(appName, versionName)
  return version
}

/** PUT /admin/applications/{app_name}/versions/{version_name} */
export async function updateVersion(
  appName: string,
  versionName: string,
  body: UpdateVersionBody
): Promise<void> {
  const { appId, version } = await resolveAppAndVersion(appName, versionName)
  const { data } = await api.put<unknown>(
    `/admin/applications/${appPathSegment(appId)}/versions/${versionPathSegment(version.id)}`,
    stripUndefined({ ...body } as Record<string, unknown>)
  )
  unwrapAdminData<null>(data)
}

/** DELETE /admin/applications/{app_name}/versions/{version_name} */
export async function deleteVersion(
  appName: string,
  versionName: string
): Promise<void> {
  const { appId, version } = await resolveAppAndVersion(appName, versionName)
  const { data } = await api.delete<unknown>(
    `/admin/applications/${appPathSegment(appId)}/versions/${versionPathSegment(version.id)}`
  )
  unwrapAdminData<null>(data)
}
