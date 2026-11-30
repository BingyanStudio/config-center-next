import { Wrench } from "lucide-react"

import { Button } from "~/components/ui/button"
import { ActionTooltip } from "~/components/ui/tooltip"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu"

type TableRowActionsProps = {
  title: string
  label: string
  children: React.ReactNode
}

export function TableRowActions({
  title,
  label,
  children,
}: TableRowActionsProps) {
  return (
    <div className="flex justify-center">
      <DropdownMenu>
        <ActionTooltip content="更多操作">
          <DropdownMenuTrigger
            render={
              <Button
                variant="secondary"
                size="icon-sm"
                className="shrink-0"
                aria-label={`${title} · 更多操作`}
              />
            }
          >
            <Wrench size={20} />
          </DropdownMenuTrigger>
        </ActionTooltip>
        <DropdownMenuContent align="center" className="min-w-32">
          <DropdownMenuGroup>
            <DropdownMenuLabel className="sr-only">{label}</DropdownMenuLabel>
            {children}
          </DropdownMenuGroup>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  )
}
