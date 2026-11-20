import { Wrench } from "lucide-react"

import { Button } from "~/components/ui/button"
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

export function TableRowActions({ title, label, children }: TableRowActionsProps) {
  return (
    <div className="flex justify-center">
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button
              variant="secondary"
              size="icon-sm"
              className="shrink-0"
              title={title}
            />
          }
        >
          <Wrench size={20} />
        </DropdownMenuTrigger>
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
