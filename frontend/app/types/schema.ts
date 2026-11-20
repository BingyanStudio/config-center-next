/** GET …/schemas 列表项与 GET …/schemas/{schema_id} 详情 */
export interface ApplicationSchema {
  id: number
  created_at: string
  updated_at: string
  name: string
  value: string
  comment: string
}

/** POST …/schemas：name、value 必填，comment 可选 */
export interface CreateSchemaBody {
  name: string
  value: string
  comment?: string
}

/** PUT …/schemas/{schema_name}：字段均可选 */
export interface UpdateSchemaBody {
  name?: string
  value?: string
  comment?: string
}
