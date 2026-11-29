/** GET /admin/applications/{app_id}/versions 列表项与 GET …/versions/{version_id} 详情 */
export interface ApplicationVersion {
  id: string
  created_at: string
  updated_at: string
  name: string
  comment: string
}

/** POST /admin/applications/{app_id}/versions */
export interface CreateVersionBody {
  name: string
  comment?: string
  from_version_id?: number
}

/** PUT /admin/applications/{app_id}/versions/{version_id} */
export interface UpdateVersionBody {
  name?: string
  comment?: string
}
