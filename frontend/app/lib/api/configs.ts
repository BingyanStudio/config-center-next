import { api } from "~/lib/api/client"
import { unwrapAdminData } from "~/lib/api/admin"
import { fetchApplicationByName } from "~/lib/api/applications"
import { fetchVersionsByAppId } from "~/lib/api/versions"
import type {
  ApplicationConfig,
  CreateConfigBody,
  UpdateConfigBody,
} from "~/types/config"

export type FetchConfigsParams = {
  name?: string
  type?: string
  order?: string
  offset?: number
  limit?: number
}

function encodeSegment(segment: string): string {
  return encodeURIComponent(segment)
}

function stripUndefined<T extends Record<string, unknown>>(obj: T): T {
  return Object.fromEntries(
    Object.entries(obj).filter(([, v]) => v !== undefined)
  ) as T
}

function listRequestParams(
  params?: FetchConfigsParams
): Record<string, unknown> | undefined {
  if (params === undefined) return undefined
  return stripUndefined({ ...params } as Record<string, unknown>)
}

async function resolveAppAndVersion(
  appName: string,
  versionName: string
): Promise<{ appId: string; versionId: string }> {
  const app = await fetchApplicationByName(appName)
  const versions = await fetchVersionsByAppId(app.id, {
    name: versionName,
  })
  const version = versions.find((v) => v.name === versionName)
  if (!version) throw new Error(`版本不存在: ${versionName}`)
  return { appId: app.id, versionId: version.id }
}

async function fetchConfigsByIds(
  appId: string,
  versionId: string,
  params?: FetchConfigsParams
): Promise<ApplicationConfig[]> {
  const { data } = await api.get<unknown>(
    `/admin/applications/${encodeSegment(appId)}/versions/${encodeSegment(versionId)}/configs`,
    { params: listRequestParams(params) }
  )
  return unwrapAdminData<ApplicationConfig[]>(data)
}

async function resolveConfigByName(
  appName: string,
  versionName: string,
  configName: string
): Promise<{
  appId: string
  versionId: string
  config: ApplicationConfig
}> {
  const { appId, versionId } = await resolveAppAndVersion(appName, versionName)
  const rows = await fetchConfigsByIds(appId, versionId, {
    name: configName,
    limit: 100,
  })
  const config = rows.find((c) => c.name === configName)
  if (!config) throw new Error(`配置不存在: ${configName}`)
  return { appId, versionId, config }
}

export async function createConfig(
  appName: string,
  versionName: string,
  body: CreateConfigBody
): Promise<void> {
  const { appId, versionId } = await resolveAppAndVersion(appName, versionName)
  const { data } = await api.post<unknown>(
    `/admin/applications/${encodeSegment(appId)}/versions/${encodeSegment(versionId)}/configs`,
    stripUndefined({ ...body } as Record<string, unknown>)
  )
  unwrapAdminData<null>(data)
}

export async function deleteConfig(
  appName: string,
  versionName: string,
  configName: string
): Promise<void> {
  const { appId, versionId, config } = await resolveConfigByName(
    appName,
    versionName,
    configName
  )
  const { data } = await api.delete<unknown>(
    `/admin/applications/${encodeSegment(appId)}/versions/${encodeSegment(versionId)}/configs/${encodeSegment(config.id)}`
  )
  unwrapAdminData<null>(data)
}

export async function fetchConfig(
  appName: string,
  versionName: string,
  configName: string
): Promise<ApplicationConfig> {
  const { config } = await resolveConfigByName(appName, versionName, configName)
  return config
}

export async function fetchConfigs(
  appName: string,
  versionName: string,
  params?: FetchConfigsParams
): Promise<ApplicationConfig[]> {
  const { appId, versionId } = await resolveAppAndVersion(appName, versionName)
  return fetchConfigsByIds(appId, versionId, params)
}

export async function fetchConfigsByVersionIds(
  appId: string,
  versionId: string,
  params?: FetchConfigsParams
): Promise<ApplicationConfig[]> {
  return fetchConfigsByIds(appId, versionId, params)
}

export async function updateConfig(
  appName: string,
  versionName: string,
  configName: string,
  body: UpdateConfigBody
): Promise<void> {
  const { appId, versionId, config } = await resolveConfigByName(
    appName,
    versionName,
    configName
  )
  const { data } = await api.put<unknown>(
    `/admin/applications/${encodeSegment(appId)}/versions/${encodeSegment(versionId)}/configs/${encodeSegment(config.id)}`,
    stripUndefined({ ...body } as Record<string, unknown>)
  )
  unwrapAdminData<null>(data)
}
