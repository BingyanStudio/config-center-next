import { api } from "~/lib/api/client"
import { unwrapAdminData } from "~/lib/api/admin"
import type {
  Application,
  CreateApplicationBody,
  UpdateApplicationBody,
} from "~/types/application"

const appByNameCache = new Map<string, Application>()
const appByNameInFlight = new Map<string, Promise<Application>>()

function appPathSegment(appName: string): string {
  return encodeURIComponent(appName)
}

function stripUndefined<T extends Record<string, unknown>>(obj: T): T {
  return Object.fromEntries(
    Object.entries(obj).filter(([, v]) => v !== undefined)
  ) as T
}

export type FetchApplicationsParams = {
  name?: string
  allow_external?: boolean
  order?: "name" | "-name" | "allow_external" | "-allow_external" | "created_at" | "-created_at" | "updated_at" | "-updated_at" | string
  offset?: number
  limit?: number
}

/** GET /admin/applications */
export async function fetchApplications(
  params?: FetchApplicationsParams
): Promise<Application[]> {
  const { data } = await api.get<unknown>("/admin/applications", {
    params: stripUndefined({ ...params } as Record<string, unknown>),
  })
  return unwrapAdminData<Application[]>(data)
}

/** GET /admin/applications?name=xxx */
export async function fetchApplicationByName(appName: string): Promise<Application> {
  const cached = appByNameCache.get(appName)
  if (cached) return cached

  const inFlight = appByNameInFlight.get(appName)
  if (inFlight) return inFlight

  const request = (async () => {
    const list = await fetchApplications({
      name: appName,
      order: "name",
    })
    const found = list.find((a) => a.name === appName)
    if (!found) throw new Error(`应用不存在: ${appName}`)
    appByNameCache.set(appName, found)
    return found
  })()

  appByNameInFlight.set(appName, request)
  try {
    return await request
  } finally {
    appByNameInFlight.delete(appName)
  }
}

/** POST /admin/applications */
export async function createApplication(
  body: CreateApplicationBody
): Promise<void> {
  const { data } = await api.post<unknown>(
    "/admin/applications",
    stripUndefined({ ...body } as Record<string, unknown>)
  )
  unwrapAdminData<null>(data)
  appByNameCache.delete(body.name)
}

/** GET /admin/applications/{app_name} */
export async function fetchApplication(appName: string): Promise<Application> {
  return fetchApplicationByName(appName)
}

/** PUT /admin/applications/{app_name}*/
export async function updateApplication(
  appName: string,
  body: UpdateApplicationBody
): Promise<void> {
  const app = await fetchApplicationByName(appName)
  const { data } = await api.put<unknown>(
    `/admin/applications/${appPathSegment(app.id)}`,
    stripUndefined({ ...body } as Record<string, unknown>)
  )
  unwrapAdminData<null>(data)
  appByNameCache.delete(appName)
  if (body.name && body.name !== appName) appByNameCache.delete(body.name)
}

/** DELETE /admin/applications/{app_name} */
export async function deleteApplication(appName: string): Promise<void> {
  const app = await fetchApplicationByName(appName)
  const { data } = await api.delete<unknown>(
    `/admin/applications/${appPathSegment(app.id)}`
  )
  unwrapAdminData<null>(data)
  appByNameCache.delete(appName)
}

/** POST /admin/applications/{app_name}/restart */
export async function restartApplication(appName: string): Promise<void> {
  const app = await fetchApplicationByName(appName)
  const { data } = await api.post<unknown>(
    `/admin/applications/${appPathSegment(app.id)}/restart`
  )
  unwrapAdminData<null>(data)
}
