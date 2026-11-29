import { LockKeyholeOpen } from "lucide-react"

import { Badge } from "~/components/ui/badge"
import { cn } from "~/lib/utils"

export const appExternalAccessBadgeClassName =
  "border-border/50 bg-secondary/50 text-secondary-foreground backdrop-blur-sm rounded!"

export function AppExternalAccessBadge({
  className,
  iconClassName = "size-5",
}: {
  className?: string
  iconClassName?: string
}) {
  return (
    <Badge
      variant="secondary"
      className={cn(appExternalAccessBadgeClassName, className)}
    >
      <LockKeyholeOpen className={iconClassName} aria-hidden />
      <span className="sr">外部</span>
    </Badge>
  )
}
