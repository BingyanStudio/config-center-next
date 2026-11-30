import type { ReactElement, ReactNode } from "react"
import { Tooltip as TooltipPrimitive } from "@base-ui/react/tooltip"

import { cn } from "~/lib/utils"

export function TooltipProvider(props: TooltipPrimitive.Provider.Props) {
  return <TooltipPrimitive.Provider delay={500} {...props} />
}

export function ActionTooltip({
  children,
  content,
  side = "top",
}: {
  children: ReactElement
  content: ReactNode
  side?: TooltipPrimitive.Positioner.Props["side"]
}) {
  return (
    <TooltipPrimitive.Root>
      <TooltipPrimitive.Trigger render={children} />
      <TooltipPrimitive.Portal>
        <TooltipPrimitive.Positioner
          className="isolate z-80"
          side={side}
          sideOffset={6}
        >
          <TooltipPrimitive.Popup
            data-slot="tooltip-content"
            className={cn(
              "max-w-64 rounded-sm border border-border bg-popover px-2 py-1 text-xs leading-relaxed text-popover-foreground",
              "origin-(--transform-origin) transition-[opacity,scale,translate] duration-150 ease-out data-starting-style:opacity-0 data-ending-style:opacity-0",
              "motion-safe:data-starting-style:scale-95 motion-safe:data-ending-style:scale-95",
              "motion-safe:data-[side=bottom]:data-starting-style:-translate-y-1 motion-safe:data-[side=left]:data-starting-style:translate-x-1 motion-safe:data-[side=right]:data-starting-style:-translate-x-1 motion-safe:data-[side=top]:data-starting-style:translate-y-1",
              "motion-reduce:transition-none"
            )}
          >
            {content}
          </TooltipPrimitive.Popup>
        </TooltipPrimitive.Positioner>
      </TooltipPrimitive.Portal>
    </TooltipPrimitive.Root>
  )
}
