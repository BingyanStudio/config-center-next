import { api } from "~/lib/api/client"
import { unwrapAdminData } from "~/lib/api/admin"
import type { ApplicationConfig } from "~/types/config"

function appPathSegment(appName: string): string {
  return encodeURIComponent(appName)
}

function configPathSegment(configName: string): string {
  return encodeURIComponent(configName)
}

/** GET /client/{app_name} */
export async function fetchClientConfigs(
  appName: string
): Promise<ApplicationConfig[]> {
  const { data } = await api.get<unknown>(
    `/client/${appPathSegment(appName)}`
  )
  return unwrapAdminData<ApplicationConfig[]>(data)
}

/** GET /client/{app_name}/{config_name} */
export async function fetchClientConfig(
  appName: string,
  configName: string
): Promise<ApplicationConfig> {
  const { data } = await api.get<unknown>(
    `/client/${appPathSegment(appName)}/${configPathSegment(configName)}`
  )
  return unwrapAdminData<ApplicationConfig>(data)
}

/** GET /client/{app_name}/{config_name}/raw */
export async function fetchClientConfigRaw(
  appName: string,
  configName: string
): Promise<string> {
  const { data } = await api.get<string>(
    `/client/${appPathSegment(appName)}/${configPathSegment(configName)}/raw`,
    { responseType: "text" }
  )
  return data
}
