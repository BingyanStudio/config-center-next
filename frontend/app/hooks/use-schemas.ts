import {
  useMutation,
  useQuery,
  useQueryClient,
  type UseMutationOptions,
  type UseQueryOptions,
} from "@tanstack/react-query"

import {
  createSchema,
  deleteSchema,
  fetchSchema,
  fetchSchemas,
  type FetchSchemasParams,
  updateSchema,
} from "~/lib/api/schemas"
import type {
  ApplicationSchema,
  CreateSchemaBody,
  UpdateSchemaBody,
} from "~/types/schema"

export const schemaQueryKeys = {
  all: ["schemas"] as const,
  list: (appName: string, listParams?: FetchSchemasParams) =>
    [...schemaQueryKeys.all, "list", appName, listParams ?? {}] as const,
  detail: (appName: string, schemaName: string) =>
    [...schemaQueryKeys.all, "detail", appName, schemaName] as const,
}

async function invalidateSchemas(qc: ReturnType<typeof useQueryClient>) {
  await qc.invalidateQueries({ queryKey: schemaQueryKeys.all })
}

export type UseSchemasQueryOptions = Omit<
  UseQueryOptions<ApplicationSchema[], Error>,
  "queryKey" | "queryFn"
> & {
  listParams?: FetchSchemasParams
}

export function useSchemasQuery(
  appName: string | undefined,
  options?: UseSchemasQueryOptions
) {
  const { listParams, ...queryOptions } = options ?? {}
  return useQuery({
    queryKey: schemaQueryKeys.list(appName ?? "", listParams),
    queryFn: () => fetchSchemas(appName!, listParams),
    enabled: Boolean(appName),
    ...queryOptions,
  })
}

export function useSchemaQuery(
  appName: string | undefined,
  schemaName: string | undefined,
  options?: Omit<
    UseQueryOptions<ApplicationSchema, Error>,
    "queryKey" | "queryFn"
  >
) {
  return useQuery({
    queryKey: schemaQueryKeys.detail(appName ?? "", schemaName ?? ""),
    queryFn: () => fetchSchema(appName!, schemaName!),
    enabled: Boolean(appName && schemaName),
    ...options,
  })
}

export function useCreateSchemaMutation(
  options?: UseMutationOptions<
    string,
    Error,
    { appName: string; body: CreateSchemaBody }
  >
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: ({ appName, body }) => createSchema(appName, body),
    onSuccess: async (data, variables, onMutateResult, context) => {
      await invalidateSchemas(qc)
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}

export function useUpdateSchemaMutation(
  options?: UseMutationOptions<
    string,
    Error,
    { appName: string; schemaName: string; body: UpdateSchemaBody }
  >
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: ({ appName, schemaName, body }) =>
      updateSchema(appName, schemaName, body),
    onSuccess: async (data, variables, onMutateResult, context) => {
      await invalidateSchemas(qc)
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}

export function useDeleteSchemaMutation(
  options?: UseMutationOptions<
    void,
    Error,
    { appName: string; schemaName: string }
  >
) {
  const qc = useQueryClient()
  const { onSuccess, ...rest } = options ?? {}
  return useMutation({
    ...rest,
    mutationFn: ({ appName, schemaName }) => deleteSchema(appName, schemaName),
    onSuccess: async (data, variables, onMutateResult, context) => {
      await invalidateSchemas(qc)
      await onSuccess?.(data, variables, onMutateResult, context)
    },
  })
}
