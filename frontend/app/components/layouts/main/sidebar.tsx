import { cn } from "~/lib/utils"
import { Button } from "~/components/ui/button"
import { Input } from "~/components/ui/input"
import { ActionTooltip } from "~/components/ui/tooltip"
import { ListFilter, X } from "lucide-react"
import { useState } from "react"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu"

type SidebarAppSort =
  | "updated_desc"
  | "updated_asc"
  | "created_desc"
  | "created_asc"
  | "name_asc"
  | "name_desc"

interface SidebarProps {
  children: React.ReactNode
  navigation?: React.ReactNode
  footer?: React.ReactNode
  width?: string
  className?: string
  filterValue?: string
  onFilterChange?: (value: string) => void
  filterExternal?: "all" | "true" | "false"
  onFilterExternalChange?: (value: "all" | "true" | "false") => void
  sort?: SidebarAppSort
  onSortChange?: (value: SidebarAppSort) => void
  onClearFilters?: () => void
}

export function Sidebar({
  children,
  navigation,
  footer,
  width = "w-(--sidebar-width)",
  className,
  filterValue,
  onFilterChange,
  filterExternal = "all",
  onFilterExternalChange,
  sort = "updated_desc",
  onSortChange,
  onClearFilters,
}: SidebarProps) {
  const [filterOpen, setFilterOpen] = useState(false)
  const hasActiveFilters =
    Boolean((filterValue ?? "").trim()) ||
    filterExternal !== "all" ||
    sort !== "updated_desc"

  return (
    <div
      className={cn(
        "flex h-full min-h-[calc(100dvh-var(--topbar-height))] flex-col border-r border-border bg-background",
        width,
        className
      )}
    >
      {navigation ? <div className="shrink-0 px-1.5">{navigation}</div> : null}
      <div className="min-h-0 w-full flex-1 overflow-y-auto px-1.5 pb-0.5">
        {children}
      </div>
      <div className="flex h-[39px] shrink-0 items-center gap-1 border-t border-border bg-background px-2 py-1">
        {filterOpen ? (
          <>
            <div className="min-w-0 flex-1">
              <DropdownMenu>
                <div className="relative">
                  <ActionTooltip content="筛选与排序">
                    <DropdownMenuTrigger
                      render={
                        <Button
                          type="button"
                          variant="secondary"
                          size="icon-sm"
                          className="absolute top-1/2 left-0.5 -translate-y-1/2 rounded-sm text-muted-foreground hover:text-foreground"
                          aria-label="筛选与排序"
                        />
                      }
                    >
                      <ListFilter />
                    </DropdownMenuTrigger>
                  </ActionTooltip>
                  <Input
                    placeholder="筛选应用"
                    className="h-7.5 pl-8.5 text-sm"
                    autoFocus
                    onKeyDown={(event) => {
                      if (event.key === "Escape") setFilterOpen(false)
                    }}
                    value={filterValue ?? ""}
                    onChange={(e) => onFilterChange?.(e.target.value)}
                  />
                </div>

                <DropdownMenuContent align="end" className="min-w-56">
                  <DropdownMenuGroup>
                    <DropdownMenuLabel className="sr-only">
                      筛选
                    </DropdownMenuLabel>
                    <DropdownMenuRadioGroup
                      value={filterExternal}
                      onValueChange={(v) =>
                        onFilterExternalChange?.(v as "all" | "true" | "false")
                      }
                    >
                      <DropdownMenuRadioItem value="all">
                        全部应用
                      </DropdownMenuRadioItem>
                      <DropdownMenuRadioItem value="true">
                        允许外网访问
                      </DropdownMenuRadioItem>
                      <DropdownMenuRadioItem value="false">
                        不允许外网访问
                      </DropdownMenuRadioItem>
                    </DropdownMenuRadioGroup>
                  </DropdownMenuGroup>

                  <DropdownMenuSeparator />

                  <DropdownMenuGroup>
                    <DropdownMenuLabel className="sr-only">
                      排序
                    </DropdownMenuLabel>
                    <DropdownMenuRadioGroup
                      value={sort}
                      onValueChange={(v) => onSortChange?.(v as SidebarAppSort)}
                    >
                      <DropdownMenuRadioItem value="updated_desc">
                        按最近更新降序
                      </DropdownMenuRadioItem>
                      <DropdownMenuRadioItem value="updated_asc">
                        按最近更新升序
                      </DropdownMenuRadioItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuRadioItem value="name_asc">
                        按名称 A→Z 排序
                      </DropdownMenuRadioItem>
                      <DropdownMenuRadioItem value="name_desc">
                        按名称 Z→A 排序
                      </DropdownMenuRadioItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuRadioItem value="created_desc">
                        按创建时间降序
                      </DropdownMenuRadioItem>
                      <DropdownMenuRadioItem value="created_asc">
                        按创建时间升序
                      </DropdownMenuRadioItem>
                    </DropdownMenuRadioGroup>
                  </DropdownMenuGroup>

                  {onClearFilters &&
                  ((filterValue ?? "").trim() ||
                    filterExternal !== "all" ||
                    sort !== "updated_desc") ? (
                    <>
                      <DropdownMenuSeparator />
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="w-full justify-start"
                        onClick={onClearFilters}
                      >
                        清除筛选
                      </Button>
                    </>
                  ) : null}
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
            <ActionTooltip content="收起筛选（Esc）">
              <Button
                type="button"
                variant="ghost"
                size="icon"
                className="size-7.5"
                aria-label="关闭筛选"
                onClick={() => setFilterOpen(false)}
              >
                <X />
              </Button>
            </ActionTooltip>
          </>
        ) : (
          <>
            <div className="min-w-0 flex-1">{footer}</div>
            <ActionTooltip
              content={
                hasActiveFilters ? "筛选应用（已启用）" : "筛选应用"
              }
            >
              <Button
                type="button"
                variant="ghost"
                size="icon"
                aria-label={
                  hasActiveFilters ? "打开筛选（筛选条件已启用）" : "打开筛选"
                }
                onClick={() => setFilterOpen(true)}
                className="relative size-7.5"
              >
                <ListFilter />
                {hasActiveFilters ? (
                  <span
                    aria-hidden="true"
                    className="absolute top-1 right-1 size-1.5 rounded-full bg-primary"
                  />
                ) : null}
              </Button>
            </ActionTooltip>
          </>
        )}
      </div>
    </div>
  )
}

interface SidebarItemProps extends Pick<React.AriaAttributes, "aria-haspopup"> {
  children: React.ReactNode
  trailing?: React.ReactNode
  isSelected?: boolean
  isLast?: boolean
  onClick?: () => void
  className?: string
}

export function SidebarItem({
  children,
  trailing,
  isSelected = false,
  isLast = false,
  onClick,
  className,
  "aria-haspopup": ariaHasPopup,
}: SidebarItemProps) {
  return (
    <div
      className={cn(
        "relative border-border py-0.5",
        isLast ? "border-0" : "border-b"
      )}
    >
      <Button
        variant={isSelected ? "default" : "ghost"}
        className={cn(
          "relative z-0 flex h-auto min-h-8 w-full min-w-0 flex-row items-center justify-start gap-2 py-1.5",
          trailing && "pr-9",
          className
        )}
        onClick={onClick}
        aria-haspopup={ariaHasPopup}
      >
        {children}
      </Button>
      {trailing ? (
        <div
          className="absolute top-1/2 right-0.5 z-10 flex -translate-y-1/2 items-center"
          onClick={(e) => e.stopPropagation()}
          onPointerDown={(e) => e.stopPropagation()}
        >
          {trailing}
        </div>
      ) : null}
    </div>
  )
}
