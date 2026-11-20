/** GET /admin/applications、GET /admin/applications/{app_id} 中的 data */
export interface Application {
  id: string
  created_at: string
  updated_at: string
  name: string
  current_version_id: string
  current_version_name: string
  allow_external: boolean
  k8s_namespace: string
  k8s_deployment: string
  comment: string
}

/** POST /admin/applications */
export interface CreateApplicationBody {
  name: string
  default_version_name: string
  allow_external: boolean
  k8s_namespace?: string
  k8s_deployment?: string
  comment?: string
}

/** PUT /admin/application/{app_name}*/
export interface UpdateApplicationBody {
  name?: string
  current_version_id?: string
  current_version_name?: string
  allow_external?: boolean
  k8s_namespace?: string | null
  k8s_deployment?: string | null
  comment?: string | null
}
