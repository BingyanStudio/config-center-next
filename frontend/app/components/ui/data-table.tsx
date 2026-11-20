"use client"

import type { ReactNode } from "react"
import { SkeletonBox } from "skullet/react"
import {
  flexRender,
  tableFeatures,
  type ColumnDef,
  type RowData,
  useTable,
} from "@tanstack/react-table"

import {
  Table,
  TableBody,
  TableCaption,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "~/components/ui/table"
import { cn } from "~/lib/utils"

const dataTableFeatures = tableFeatures({})

export type DataTableColumnDef<TData extends RowData> = ColumnDef<
  typeof dataTableFeatures,
  TData
>

interface DataTableProps<TData extends RowData> {
  columns: DataTableColumnDef<TData>[]
  data: TData[]
  className?: string
  caption?: ReactNode
  emptyRowContent?: ReactNode
  isLoading?: boolean
  loadingLabel?: string
}

export function TableLoadingRows({
  columns,
  label = "正在加载数据",
}: {
  columns: number
  label?: string
}) {
  return (
    <>
      {Array.from({ length: 5 }, (_, row) => (
        <TableRow key={row}>
          {Array.from({ length: columns }, (_, column) => (
            <TableCell key={column}>
              {row === 0 && column === 0 ? (
                <span role="status" className="sr-only">
                  {label}
                </span>
              ) : null}
              <span aria-hidden="true">
                <SkeletonBox
                  width={
                    column === columns - 1
                      ? "45%"
                      : `${60 + ((row + column) % 3) * 10}%`
                  }
                  height="1em"
                  radius="4px"
                />
              </span>
            </TableCell>
          ))}
        </TableRow>
      ))}
    </>
  )
}

export function DataTable<TData extends RowData>({
  columns,
  data,
  className,
  caption,
  emptyRowContent,
  isLoading = false,
  loadingLabel,
}: DataTableProps<TData>) {
  const table = useTable({
    features: dataTableFeatures,
    data,
    columns,
  })

  return (
    <Table className={cn(className)} aria-busy={isLoading}>
      {caption != null ? <TableCaption>{caption}</TableCaption> : null}
      <TableHeader>
        {table.getHeaderGroups().map((headerGroup) => (
          <TableRow key={headerGroup.id}>
            {headerGroup.headers.map((header) => (
              <TableHead key={header.id}>
                {header.isPlaceholder
                  ? null
                  : flexRender(
                      header.column.columnDef.header,
                      header.getContext()
                    )}
              </TableHead>
            ))}
          </TableRow>
        ))}
      </TableHeader>
      <TableBody>
        {isLoading ? (
          <TableLoadingRows
            columns={table.getAllLeafColumns().length}
            label={loadingLabel}
          />
        ) : table.getRowModel().rows.length ? (
          table.getRowModel().rows.map((row) => (
            <TableRow key={row.id} className="align-top">
              {row.getAllCells().map((cell) => (
                <TableCell key={cell.id}>
                  {flexRender(cell.column.columnDef.cell, cell.getContext())}
                </TableCell>
              ))}
            </TableRow>
          ))
        ) : (
          <TableRow>
            <TableCell
              colSpan={columns.length}
              className="h-24 text-center text-sm text-muted-foreground"
            >
              {emptyRowContent ?? "暂无数据"}
            </TableCell>
          </TableRow>
        )}
      </TableBody>
    </Table>
  )
}
