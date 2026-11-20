import * as React from "react"
import { ScrollArea as ScrollAreaPrimitive } from "@base-ui/react/scroll-area"

import { cn } from "~/lib/utils"

function ScrollArea({
  className,
  children,
  hideScrollbarUntilHover = true,
  ...props
}: ScrollAreaPrimitive.Root.Props & {
  hideScrollbarUntilHover?: boolean
}) {
  return (
    <ScrollAreaPrimitive.Root
      data-slot="scroll-area"
      className={cn("relative", hideScrollbarUntilHover && "group", className)}
      {...props}
    >
      <ScrollAreaPrimitive.Viewport
        data-slot="scroll-area-viewport"
        className="size-full rounded-[inherit] transition-[color,box-shadow] outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-1"
      >
        {children}
      </ScrollAreaPrimitive.Viewport>
      <ScrollBar hideUntilHover={hideScrollbarUntilHover} />
      <ScrollAreaPrimitive.Corner />
    </ScrollAreaPrimitive.Root>
  )
}

function ScrollBar({
  className,
  orientation = "vertical",
  hideUntilHover = true,
  ...props
}: ScrollAreaPrimitive.Scrollbar.Props & {
  hideUntilHover?: boolean
}) {
  const isVertical = orientation === "vertical"

  return (
    <ScrollAreaPrimitive.Scrollbar
      data-slot="scroll-area-scrollbar"
      data-orientation={orientation}
      orientation={orientation}
      className={cn(
        "group/sbar flex touch-none select-none transition-[opacity,colors] duration-200",
        "data-horizontal:h-2.5 data-horizontal:flex-col data-horizontal:py-0.5",
        "data-vertical:h-full data-vertical:w-2.5 data-vertical:px-0.5",
        hideUntilHover &&
          "opacity-0 transition-opacity duration-200 group-hover:opacity-100 group-focus-within:opacity-100 data-hovering:opacity-100 data-scrolling:opacity-100",
        className
      )}
      {...props}
    >
      <ScrollAreaPrimitive.Thumb
        data-slot="scroll-area-thumb"
        className={cn(
          "relative flex-1 rounded-full border border-border/60 bg-muted-foreground/30 transition-[background-color,border-color,width,height] duration-150",
          "group-data-hovering/sbar:border-border/80 group-data-hovering/sbar:bg-muted-foreground/45",
          "group-data-scrolling/sbar:border-border group-data-scrolling/sbar:bg-muted-foreground/55",
          isVertical
            ? "mx-auto my-1 w-1 min-w-1 max-w-1 group-data-hovering/sbar:w-1.5 group-data-scrolling/sbar:w-1.5"
            : "my-auto mx-1 h-1 min-h-1 max-h-1 group-data-hovering/sbar:h-1.5 group-data-scrolling/sbar:h-1.5"
        )}
      />
    </ScrollAreaPrimitive.Scrollbar>
  )
}

export { ScrollArea, ScrollBar }
