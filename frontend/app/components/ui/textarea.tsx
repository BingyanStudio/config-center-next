import * as React from "react"

import { cn } from "~/lib/utils"
import { textControlStyles } from "./styles"

function Textarea({ className, ...props }: React.ComponentProps<"textarea">) {
  return (
    <textarea
      data-slot="textarea"
      data-vaul-no-drag=""
      className={cn(
        textControlStyles,
        "flex field-sizing-content min-h-14 w-full px-2.5 py-1.5",
        className
      )}
      {...props}
    />
  )
}

export { Textarea }
