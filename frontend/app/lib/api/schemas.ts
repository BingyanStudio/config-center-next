import { api } from "~/lib/api/client"
import { unwrapAdminData } from "~/lib/api/admin"
import { fetchApplicationByName } from "~/lib/api/applications"
import type {
  ApplicationSchema,
  CreateSchemaBody,
  UpdateSchemaBody,
} from "~/types/schema"

export type FetchSchemasParams = {
  name?: string
  order?: string
  offset?: number
  limit?: number
}

function encodeSegment(segment: string | number): string {
  return encodeURIComponent(String(segment))
}

function stripUndefined<T extends Record<string, unknown>>(obj: T): T {
  return Object.fromEntries(
    Object.entries(obj).filter(([, v]) => v !== undefined)
  ) as T
}

function listRequestParams(
  params?: FetchSchemasParams
): Record<string, unknown> | undefined {
  if (params === undefined) return undefined
  return stripUndefined({ ...params } as Record<string, unknown>)
}

async function fetchSchemasByAppId(
  appId: string,
  params?: FetchSchemasParams
): Promise<ApplicationSchema[]> {
  const { data } = await api.get<unknown>(
    `/admin/applications/${encodeSegment(appId)}/schemas`,
    { params: listRequestParams(params) }
  )
  return unwrapAdminData<ApplicationSchema[]>(data)
}

async function resolveSchemaByName(
  appName: string,
  schemaName: string
): Promise<{ appId: string; schema: ApplicationSchema }> {
  const app = await fetchApplicationByName(appName)
  const rows = await fetchSchemasByAppId(app.id, {
    name: schemaName,
    limit: 100,
  })
  const schema = rows.find((s) => s.name === schemaName)
  if (!schema) throw new Error(`Schema 不存在: ${schemaName}`)
  return { appId: app.id, schema }
}

export async function createSchema(
  appName: string,
  body: CreateSchemaBody
): Promise<string> {
  const app = await fetchApplicationByName(appName)
  const { data } = await api.post<unknown>(
    `/admin/applications/${encodeSegment(app.id)}/schemas`,
    stripUndefined({ ...body } as Record<string, unknown>)
  )
  return unwrapAdminData<string>(data)
}

export async function deleteSchema(
  appName: string,
  schemaName: string
): Promise<void> {
  const { appId, schema } = await resolveSchemaByName(appName, schemaName)
  const { data } = await api.delete<unknown>(
    `/admin/applications/${encodeSegment(appId)}/schemas/${encodeSegment(schema.id)}`
  )
  unwrapAdminData<null>(data)
}

export async function fetchSchema(
  appName: string,
  schemaName: string
): Promise<ApplicationSchema> {
  const { schema } = await resolveSchemaByName(appName, schemaName)
  return schema
}

export async function fetchSchemas(
  appName: string,
  params?: FetchSchemasParams
): Promise<ApplicationSchema[]> {
  const app = await fetchApplicationByName(appName)
  return fetchSchemasByAppId(app.id, params)
}

export async function updateSchema(
  appName: string,
  schemaName: string,
  body: UpdateSchemaBody
): Promise<string> {
  const { appId, schema } = await resolveSchemaByName(appName, schemaName)
  const { data } = await api.put<unknown>(
    `/admin/applications/${encodeSegment(appId)}/schemas/${encodeSegment(schema.id)}`,
    stripUndefined({ ...body } as Record<string, unknown>)
  )
  return unwrapAdminData<string>(data)
}
