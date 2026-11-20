import {
  useMutation,
  useQuery,
  useQueryClient,
  type UseMutationOptions,
  type UseQueryOptions,
} from "@tanstack/react-query"

import {
  createApplication,
  deleteApplication,
  fetchApplication,
  fetchApplications,
  restartApplication,
  updateApplication,
} from "~/lib/api/applications"
import type { FetchApplicationsParams } from "~/lib/api/applications"
import type {
  Application,
  CreateApplicationBody,
  UpdateApplicationBody,
} from "~/types/application"

export const applicationQueryKeys = {
  all: ["applications"] as const,
  list: () => [...applicationQueryKeys.all, "list"] as const,
  listWithParams: (params: FetchApplicationsParams) =>
    [...applicationQueryKeys.all, "list", params] as const,
  detail: (appName: string) =>
    [...applicationQueryKeys.all, "detail", appName] as const,
}

export function useApplicationsQuery(
  options?: Omit<UseQueryOptions<Application[], Error>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: applicationQueryKeys.list(),
    queryFn: () => fetchApplications(),
    ...options,
  })
}

export function useApplicationsQueryWithParams(
  params: FetchApplicationsParams,
  options?: Omit<UseQueryOptions<Application[], Error>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: applicationQueryKeys.listWithParams(params),
    queryFn: () => fetchApplications(params),
    ...options,
  })
}

export function useApplicationQuery(
  appName: string | undefined,
  options?: Omit<UseQueryOptions<Application, Error>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: applicationQueryKeys.detail(appName ?? ""),
    queryFn: () => fetchApplication(appName!),
    enabled: Boolean(appName),
    ...options,
  })
}

export function useCreateApplicationMutation(
  options?: UseMutationOptions<void, Error, CreateApplicationBody>
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: createApplication,
    onSuccess: async (data, variables, onMutateResult, context) => {
      await qc.invalidateQueries({ queryKey: applicationQueryKeys.all })
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}

export function useUpdateApplicationMutation(
  options?: UseMutationOptions<
    void,
    Error,
    { appName: string; body: UpdateApplicationBody }
  >
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: ({ appName, body }) => updateApplication(appName, body),
    onSuccess: async (data, variables, onMutateResult, context) => {
      await qc.invalidateQueries({ queryKey: applicationQueryKeys.all })
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}

export function useDeleteApplicationMutation(
  options?: UseMutationOptions<void, Error, string>
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: deleteApplication,
    onSuccess: async (data, variables, onMutateResult, context) => {
      await qc.invalidateQueries({ queryKey: applicationQueryKeys.all })
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}

export function useRestartApplicationMutation(
  options?: UseMutationOptions<void, Error, string>
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: restartApplication,
    onSuccess: async (data, variables, onMutateResult, context) => {
      await qc.invalidateQueries({ queryKey: applicationQueryKeys.all })
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}
