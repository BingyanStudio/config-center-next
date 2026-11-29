import {
  useMutation,
  useQuery,
  useQueryClient,
  type UseMutationOptions,
  type UseQueryOptions,
} from "@tanstack/react-query"

import {
  createVersion,
  deleteVersion,
  fetchVersion,
  fetchVersions,
  updateVersion,
} from "~/lib/api/versions"
import type {
  ApplicationVersion,
  CreateVersionBody,
  UpdateVersionBody,
} from "~/types/version"

import { applicationQueryKeys } from "~/hooks/use-applications"

export const versionQueryKeys = {
  all: ["versions"] as const,
  list: (appName: string) =>
    [...versionQueryKeys.all, "list", appName] as const,
  detail: (appName: string, versionName: string) =>
    [...versionQueryKeys.all, "detail", appName, versionName] as const,
}

export function useVersionsQuery(
  appName: string | undefined,
  options?: Omit<
    UseQueryOptions<ApplicationVersion[], Error>,
    "queryKey" | "queryFn"
  >
) {
  return useQuery({
    queryKey: versionQueryKeys.list(appName ?? ""),
    queryFn: () => fetchVersions(appName!),
    enabled: Boolean(appName),
    ...options,
  })
}

export function useVersionQuery(
  appName: string | undefined,
  versionName: string | undefined,
  options?: Omit<
    UseQueryOptions<ApplicationVersion, Error>,
    "queryKey" | "queryFn"
  >
) {
  return useQuery({
    queryKey: versionQueryKeys.detail(appName ?? "", versionName ?? ""),
    queryFn: () => fetchVersion(appName!, versionName!),
    enabled: Boolean(appName && versionName),
    ...options,
  })
}

async function invalidateVersionAndApplications(
  qc: ReturnType<typeof useQueryClient>
) {
  await qc.invalidateQueries({ queryKey: versionQueryKeys.all })
  await qc.invalidateQueries({ queryKey: applicationQueryKeys.all })
}

export function useCreateVersionMutation(
  options?: UseMutationOptions<
    void,
    Error,
    { appName: string; body: CreateVersionBody }
  >
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: ({ appName, body }) => createVersion(appName, body),
    onSuccess: async (data, variables, onMutateResult, context) => {
      await invalidateVersionAndApplications(qc)
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}

export function useUpdateVersionMutation(
  options?: UseMutationOptions<
    void,
    Error,
    { appName: string; versionName: string; body: UpdateVersionBody }
  >
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: ({ appName, versionName, body }) =>
      updateVersion(appName, versionName, body),
    onSuccess: async (data, variables, onMutateResult, context) => {
      await invalidateVersionAndApplications(qc)
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}

export function useDeleteVersionMutation(
  options?: UseMutationOptions<
    void,
    Error,
    { appName: string; versionName: string }
  >
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: ({ appName, versionName }) =>
      deleteVersion(appName, versionName),
    onSuccess: async (data, variables, onMutateResult, context) => {
      await invalidateVersionAndApplications(qc)
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}
