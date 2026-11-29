/** 配置内容类型，与后端约定一致 */
export const CONFIG_VALUE_TYPES = ["str", "json", "yaml", "toml"] as const
export type ConfigValueType = (typeof CONFIG_VALUE_TYPES)[number]

/** GET …/configs 列表项与 GET …/configs/{config_name} 详情 */
export interface ApplicationConfig {
  id: string
  created_at: string
  updated_at: string
  name: string
  type: string
  schema_id: number
  schema_name: string
  value: string
  comment: string
}

/** POST …/configs 新建：name、type 必选；comment、value、schema_id 可选 */
export interface CreateConfigBody {
  name: string
  type: ConfigValueType
  comment?: string
  value?: string
  schema_id?: number
}

/** PUT …/configs/{config_name} 更新 */
export interface UpdateConfigBody {
  name?: string
  value?: string
  type?: ConfigValueType
  schema_id?: number | null
  comment?: string
}
