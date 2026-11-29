import { useQuery, type UseQueryOptions } from "@tanstack/react-query"

import {
  fetchClientConfig,
  fetchClientConfigs,
  fetchClientConfigRaw,
} from "~/lib/api/client-configs"
import type { ApplicationConfig } from "~/types/config"

export const clientConfigQueryKeys = {
  all: ["client-configs"] as const,
  list: (appName: string) =>
    [...clientConfigQueryKeys.all, "list", appName] as const,
  detail: (appName: string, configName: string) =>
    [...clientConfigQueryKeys.all, "detail", appName, configName] as const,
  raw: (appName: string, configName: string) =>
    [...clientConfigQueryKeys.all, "raw", appName, configName] as const,
}

export function useClientConfigsQuery(
  appName: string | undefined,
  options?: Omit<
    UseQueryOptions<ApplicationConfig[], Error>,
    "queryKey" | "queryFn"
  >
) {
  return useQuery({
    queryKey: clientConfigQueryKeys.list(appName ?? ""),
    queryFn: () => fetchClientConfigs(appName!),
    enabled: Boolean(appName),
    ...options,
  })
}

export function useClientConfigQuery(
  appName: string | undefined,
  configName: string | undefined,
  options?: Omit<
    UseQueryOptions<ApplicationConfig, Error>,
    "queryKey" | "queryFn"
  >
) {
  return useQuery({
    queryKey: clientConfigQueryKeys.detail(appName ?? "", configName ?? ""),
    queryFn: () => fetchClientConfig(appName!, configName!),
    enabled: Boolean(appName && configName),
    ...options,
  })
}

export function useClientConfigRawQuery(
  appName: string | undefined,
  configName: string | undefined,
  options?: Omit<UseQueryOptions<string, Error>, "queryKey" | "queryFn">
) {
  return useQuery({
    queryKey: clientConfigQueryKeys.raw(appName ?? "", configName ?? ""),
    queryFn: () => fetchClientConfigRaw(appName!, configName!),
    enabled: Boolean(appName && configName),
    ...options,
  })
}
