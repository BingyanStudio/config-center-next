"use client"

import { useEffect, useState, type ReactNode } from "react"
import { Rocket } from "lucide-react"

import {
  FORM_DIALOG_DESKTOP_MEDIA,
  useVaulDrawerRootProps,
} from "~/components/dialog/layout/dialog-layout"
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogMedia,
  AlertDialogTitle,
} from "~/components/ui/alert-dialog"
import { Button } from "~/components/ui/button"
import {
  Drawer,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
} from "~/components/ui/drawer"
import { Spinner } from "~/components/ui/spinner"
import { useLockedMediaQuery } from "~/hooks/use-locked-media-query"
import { cn } from "~/lib/utils"

export interface ConfirmDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: string
  description?: ReactNode
  confirmLabel?: string
  cancelLabel?: string
  /** Return false to keep the dialog open, for example after a handled API error. */
  onConfirm: () => void | boolean | Promise<void | boolean>
  size?: "default" | "sm"
  isPending?: boolean
  mediaClassName?: string
  mediaIcon?: ReactNode
  intent?: "destructive" | "primary"
}

export function ConfirmDialog({
  open,
  onOpenChange,
  title,
  description,
  confirmLabel = "删除",
  cancelLabel = "取消",
  onConfirm,
  size = "default",
  isPending: isPendingProp = false,
  mediaClassName,
  mediaIcon,
  intent = "destructive",
}: ConfirmDialogProps) {
  const [submitting, setSubmitting] = useState(false)
  const busy = submitting || isPendingProp
  const isPrimary = intent === "primary"
  const isDesktop = useLockedMediaQuery(FORM_DIALOG_DESKTOP_MEDIA, open)
  const vaulDrawerProps = useVaulDrawerRootProps()

  useEffect(() => {
    if (!open) setSubmitting(false)
  }, [open])

  async function handleConfirm() {
    setSubmitting(true)
    try {
      const result = await Promise.resolve(onConfirm())
      if (result !== false) onOpenChange(false)
    } finally {
      setSubmitting(false)
    }
  }

  function handleOpenChange(nextOpen: boolean) {
    if (!nextOpen && busy) return
    onOpenChange(nextOpen)
  }

  const iconEl =
    mediaIcon ??
    (isPrimary ? <Rocket className="size-6" /> : null)

  const mediaWrapClass = cn(
    isPrimary
      ? "bg-primary/10 text-primary dark:bg-primary/20 dark:text-primary"
      : "bg-destructive/10 text-destructive dark:bg-destructive/20 dark:text-destructive",
    mediaClassName
  )

  const confirmButton = (
    <Button
      type="button"
      variant={isPrimary ? "default" : "destructive"}
      className="inline-flex min-w-0 flex-1 items-center justify-center gap-2"
      disabled={busy}
      onClick={() => void handleConfirm()}
    >
      {busy ? <Spinner className="size-4" /> : null}
      {confirmLabel}
    </Button>
  )

  if (!isDesktop) {
    return (
      <Drawer
        open={open}
        onOpenChange={handleOpenChange}
        dismissible={!busy}
        {...vaulDrawerProps}
      >
        <DrawerContent
          className={cn(
            "flex min-h-0 w-full max-w-none flex-col gap-0 rounded-t-lg bg-background p-0 shadow-xs outline-none"
          )}
        >
          <DrawerHeader className="flex min-h-0 flex-auto flex-col items-center gap-2.5 overflow-y-auto overscroll-contain px-4 pt-4 pb-4 text-center">
            {iconEl ? (
              <div
                className={cn(
                  "inline-flex size-10 shrink-0 items-center justify-center rounded-md bg-muted/70 ring-1 ring-border *:[svg:not([class*='size-'])]:size-6",
                  mediaWrapClass
                )}
              >
                {iconEl}
              </div>
            ) : null}
            <DrawerTitle>{title}</DrawerTitle>
            {description != null ? (
              <DrawerDescription className="wrap-anywhere">
                {description}
              </DrawerDescription>
            ) : null}
          </DrawerHeader>
          <DrawerFooter className="mt-0 flex shrink-0 flex-row gap-2 bg-background px-4 pt-3">
            {confirmButton}
            <DrawerClose asChild>
              <Button
                variant="outline"
                disabled={busy}
                className="inline-flex min-w-0 flex-1 justify-center"
              >
                {cancelLabel}
              </Button>
            </DrawerClose>
          </DrawerFooter>
        </DrawerContent>
      </Drawer>
    )
  }

  return (
    <AlertDialog open={open} onOpenChange={handleOpenChange}>
      <AlertDialogContent size={size}>
        <AlertDialogHeader>
          {iconEl ? (
            <AlertDialogMedia className={mediaWrapClass}>
              {iconEl}
            </AlertDialogMedia>
          ) : null}
          <AlertDialogTitle>{title}</AlertDialogTitle>
          {description != null ? (
            <AlertDialogDescription>{description}</AlertDialogDescription>
          ) : null}
        </AlertDialogHeader>
        <AlertDialogFooter className="flex! flex-row! gap-2 border-0 bg-background">
          {confirmButton}
          <AlertDialogCancel
            variant="outline"
            disabled={busy}
            className="inline-flex min-w-0 flex-1 justify-center"
          >
            {cancelLabel}
          </AlertDialogCancel>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
