import { api } from "./client"
import { unwrapAdminData } from "./admin"
import type { CreatedUserApiKey, UserApiKey } from "~/types/user-api-key"

export async function fetchUserApiKeys(
  signal?: AbortSignal
): Promise<UserApiKey[]> {
  const { data } = await api.get("/user/api-keys", { signal })
  return unwrapAdminData<UserApiKey[]>(data)
}

// Call directly, not through a mutation cache: the response contains a one-time secret.
export async function createUserApiKey(
  name: string
): Promise<CreatedUserApiKey> {
  const { data } = await api.post("/user/api-keys", { name })
  return unwrapAdminData<CreatedUserApiKey>(data)
}

export async function deleteUserApiKey(id: number): Promise<void> {
  const { data } = await api.delete(`/user/api-keys/${id}`)
  unwrapAdminData<null>(data)
}
