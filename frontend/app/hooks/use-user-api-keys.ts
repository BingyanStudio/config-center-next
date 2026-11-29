import { useQuery } from "@tanstack/react-query"

import { fetchUserApiKeys } from "~/lib/api/user-api-keys"

export const userApiKeyQueryKey = ["user-api-keys"] as const

export function useUserApiKeysQuery() {
  return useQuery({
    queryKey: userApiKeyQueryKey,
    queryFn: ({ signal }) => fetchUserApiKeys(signal),
    staleTime: 0,
    gcTime: 0,
    retry: false,
  })
}