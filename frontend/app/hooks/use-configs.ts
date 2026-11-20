import {
  useMutation,
  useQuery,
  useQueryClient,
  type UseMutationOptions,
  type UseQueryOptions,
} from "@tanstack/react-query"

import {
  createConfig,
  deleteConfig,
  fetchConfig,
  fetchConfigs,
  fetchConfigsByVersionIds,
  type FetchConfigsParams,
  updateConfig,
} from "~/lib/api/configs"
import type {
  ApplicationConfig,
  CreateConfigBody,
  UpdateConfigBody,
} from "~/types/config"

export const configQueryKeys = {
  all: ["configs"] as const,
  list: (
    appName: string,
    versionName: string,
    listParams?: FetchConfigsParams
  ) =>
    [
      ...configQueryKeys.all,
      "list",
      appName,
      versionName,
      listParams ?? {},
    ] as const,
  detail: (appName: string, versionName: string, configName: string) =>
    [
      ...configQueryKeys.all,
      "detail",
      appName,
      versionName,
      configName,
    ] as const,
}

async function invalidateConfigs(qc: ReturnType<typeof useQueryClient>) {
  await qc.invalidateQueries({ queryKey: configQueryKeys.all })
}

export type UseConfigsQueryOptions = Omit<
  UseQueryOptions<ApplicationConfig[], Error>,
  "queryKey" | "queryFn"
> & {
  listParams?: FetchConfigsParams
  resolved?: { appId: string; versionId: string }
}

export function useConfigsQuery(
  appName: string | undefined,
  versionName: string | undefined,
  options?: UseConfigsQueryOptions
) {
  const { listParams, resolved, ...queryOptions } = options ?? {}
  const byIds = Boolean(resolved?.appId && resolved?.versionId)
  return useQuery({
    queryKey: configQueryKeys.list(
      appName ?? "",
      versionName ?? "",
      listParams
    ),
    queryFn: () =>
      byIds && resolved
        ? fetchConfigsByVersionIds(
            resolved.appId,
            resolved.versionId,
            listParams
          )
        : fetchConfigs(appName!, versionName!, listParams),
    enabled: Boolean(appName && versionName),
    ...queryOptions,
  })
}

export function useConfigQuery(
  appName: string | undefined,
  versionName: string | undefined,
  configName: string | undefined,
  options?: Omit<
    UseQueryOptions<ApplicationConfig, Error>,
    "queryKey" | "queryFn"
  >
) {
  return useQuery({
    queryKey: configQueryKeys.detail(
      appName ?? "",
      versionName ?? "",
      configName ?? ""
    ),
    queryFn: () => fetchConfig(appName!, versionName!, configName!),
    enabled: Boolean(appName && versionName && configName),
    ...options,
  })
}

export function useCreateConfigMutation(
  options?: UseMutationOptions<
    void,
    Error,
    { appName: string; versionName: string; body: CreateConfigBody }
  >
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: ({ appName, versionName, body }) =>
      createConfig(appName, versionName, body),
    onSuccess: async (data, variables, onMutateResult, context) => {
      await invalidateConfigs(qc)
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}

export function useUpdateConfigMutation(
  options?: UseMutationOptions<
    void,
    Error,
    {
      appName: string
      versionName: string
      configName: string
      body: UpdateConfigBody
    }
  >
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: ({ appName, versionName, configName, body }) =>
      updateConfig(appName, versionName, configName, body),
    onSuccess: async (data, variables, onMutateResult, context) => {
      await invalidateConfigs(qc)
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}

export function useDeleteConfigMutation(
  options?: UseMutationOptions<
    void,
    Error,
    { appName: string; versionName: string; configName: string }
  >
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: ({ appName, versionName, configName }) =>
      deleteConfig(appName, versionName, configName),
    onSuccess: async (data, variables, onMutateResult, context) => {
      await invalidateConfigs(qc)
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}
