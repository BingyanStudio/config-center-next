"use client"

import * as React from "react"
import { Dialog as DialogPrimitive } from "@base-ui/react/dialog"

import { cn } from "~/lib/utils"
import { ActionTooltip } from "~/components/ui/tooltip"
import { Button } from "~/components/ui/button"
import { X } from "lucide-react"
import { dialogOverlayStyles, dialogTitleStyles } from "./styles"

function Dialog({ ...props }: DialogPrimitive.Root.Props) {
  return <DialogPrimitive.Root data-slot="dialog" {...props} />
}

function DialogTrigger({ ...props }: DialogPrimitive.Trigger.Props) {
  return <DialogPrimitive.Trigger data-slot="dialog-trigger" {...props} />
}

function DialogPortal({ ...props }: DialogPrimitive.Portal.Props) {
  return <DialogPrimitive.Portal data-slot="dialog-portal" {...props} />
}

function DialogClose({ ...props }: DialogPrimitive.Close.Props) {
  return <DialogPrimitive.Close data-slot="dialog-close" {...props} />
}

function DialogOverlay({
  className,
  ...props
}: DialogPrimitive.Backdrop.Props) {
  return (
    <DialogPrimitive.Backdrop
      data-slot="dialog-overlay"
      className={cn(dialogOverlayStyles, className)}
      {...props}
    />
  )
}

function DialogContent({
  className,
  children,
  showCloseButton = true,
  ...props
}: DialogPrimitive.Popup.Props & {
  showCloseButton?: boolean
}) {
  return (
    <DialogPortal>
      <DialogOverlay />
      <DialogPrimitive.Viewport className="fixed inset-0 z-50 overflow-y-auto p-4 sm:p-6">
        <div className="flex min-h-full w-full items-center justify-center">
          <DialogPrimitive.Popup
            data-slot="dialog-content"
            className={cn(
              "relative z-50 grid w-full max-w-(--dialog-content-max-width) gap-3.5 overflow-y-auto rounded-lg bg-background p-4 text-sm shadow-xs ring-1 ring-border/80 outline-none",
              "max-h-[min(90dvh,calc(100dvh-2rem))] origin-center transform-gpu",
              "transition-[opacity,translate,scale] duration-150 ease-out motion-reduce:duration-0",
              "data-starting-style:translate-y-1 data-starting-style:scale-[0.98] data-starting-style:opacity-0",
              "data-ending-style:translate-y-1 data-ending-style:scale-[0.98] data-ending-style:opacity-0",
              className
            )}
            {...props}
          >
            {children}
            {showCloseButton && (
              <ActionTooltip content="关闭弹窗" side="left">
                <DialogPrimitive.Close
                  data-slot="dialog-close"
                  render={
                    <Button
                      variant="ghost"
                      className="absolute top-2 right-2 text-muted-foreground hover:text-foreground"
                      size="icon-sm"
                    />
                  }
                >
                  <X />
                  <span className="sr-only">关闭弹窗</span>
                </DialogPrimitive.Close>
              </ActionTooltip>
            )}
          </DialogPrimitive.Popup>
        </div>
      </DialogPrimitive.Viewport>
    </DialogPortal>
  )
}

function DialogHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="dialog-header"
      className={cn("mb-2 flex flex-col gap-2.5", className)}
      {...props}
    />
  )
}

function DialogFooter({
  className,
  showCloseButton = false,
  children,
  ...props
}: React.ComponentProps<"div"> & {
  showCloseButton?: boolean
}) {
  return (
    <div
      data-slot="dialog-footer"
      className={cn(
        "-mx-4 -mb-4 flex flex-col-reverse gap-2 rounded-b-lg border-t bg-muted/20 p-4 sm:flex-row sm:justify-end",
        className
      )}
      {...props}
    >
      {children}
      {showCloseButton && (
        <DialogPrimitive.Close render={<Button variant="outline" />}>
          Close
        </DialogPrimitive.Close>
      )}
    </div>
  )
}

function DialogTitle({ className, ...props }: DialogPrimitive.Title.Props) {
  return (
    <DialogPrimitive.Title
      data-slot="dialog-title"
      className={cn(dialogTitleStyles, className)}
      {...props}
    />
  )
}

function DialogDescription({
  className,
  ...props
}: DialogPrimitive.Description.Props) {
  return (
    <DialogPrimitive.Description
      data-slot="dialog-description"
      className={cn(
        "text-sm leading-relaxed text-muted-foreground *:[a]:underline *:[a]:underline-offset-3 *:[a]:hover:text-foreground",
        className
      )}
      {...props}
    />
  )
}

export {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogOverlay,
  DialogPortal,
  DialogTitle,
  DialogTrigger,
}
