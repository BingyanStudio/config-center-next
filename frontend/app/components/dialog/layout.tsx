"use client"

import type { Dialog as DialogPrimitive } from "@base-ui/react/dialog"
import {
  cloneElement,
  createContext,
  isValidElement,
  useContext,
  type ComponentProps,
  type ReactNode,
} from "react"
import { X } from "lucide-react"
import { SkeletonBox } from "skullet/react"

import { Button } from "~/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "~/components/ui/dialog"
import {
  Drawer,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
  DrawerTrigger,
} from "~/components/ui/drawer"
import { Spinner } from "~/components/ui/spinner"
import { useLockedMediaQuery, useMediaQuery } from "~/hooks/use-media-query"
import { cn } from "~/lib/utils"
import { ActionTooltip } from "~/components/ui/tooltip"
import { formatApiErrorMessage } from "~/lib/errors/api"

export const FORM_DIALOG_DESKTOP_MEDIA = "(min-width: 768px)"

const ResponsiveFormLayoutContext = createContext<boolean | null>(null)

function useResponsiveFormIsDesktop(): boolean {
  const fromContext = useContext(ResponsiveFormLayoutContext)
  if (fromContext !== null) return fromContext
  return useMediaQuery(FORM_DIALOG_DESKTOP_MEDIA)
}

export const VAUL_DRAWER_PORTAL_FRIENDLY_PROPS: Pick<
  ComponentProps<typeof Drawer>,
  "modal" | "handleOnly" | "shouldScaleBackground"
> = {
  modal: true,
  handleOnly: false,
  shouldScaleBackground: true,
}

export function useVaulDrawerRootProps(): Pick<
  ComponentProps<typeof Drawer>,
  "modal" | "handleOnly" | "shouldScaleBackground"
> {
  const reduceMotion = useMediaQuery("(prefers-reduced-motion: reduce)")
  // Portal to body, like desktop dialogs, outside the application's isolated layer.
  return {
    ...VAUL_DRAWER_PORTAL_FRIENDLY_PROPS,
    shouldScaleBackground: !reduceMotion,
  }
}

export const SHEET_MAX_HEIGHT_CLASS =
  "max-h-[min(calc(100dvh-var(--topbar-height)),920px)]"
const SHEET_HEIGHT_FIT_CLASS = "min-h-fit"

const drawerChromeClassName = cn(
  "flex min-h-0 w-full max-w-none flex-col gap-0 overflow-hidden rounded-t-lg p-0",
  "bg-background shadow-xs outline-none"
)

const drawerCloseButtonClassName =
  "absolute top-3 right-3 text-muted-foreground hover:text-foreground"

const drawerHeaderShellClassName =
  "shrink-0 py-3 pr-12 pl-4 text-left group-data-[vaul-drawer-direction=bottom]/drawer-content:text-left"

const drawerScrollBodyClassName = cn(
  "flex min-h-0 flex-auto touch-pan-y flex-col overflow-y-auto overscroll-contain"
)

const formDrawerBodyClassName = cn(
  drawerScrollBodyClassName,
  "gap-4 px-4 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))]"
)

const formDialogDesktopClassName = cn(
  "max-w-md",
  SHEET_HEIGHT_FIT_CLASS,
  SHEET_MAX_HEIGHT_CLASS
)

export function ResponsiveFormRoot({
  open,
  onOpenChange,
  modal = true,
  children,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  modal?: boolean
  children: React.ReactNode
}) {
  const isDesktop = useLockedMediaQuery(FORM_DIALOG_DESKTOP_MEDIA, open)
  const vaulDrawerProps = useVaulDrawerRootProps()
  if (isDesktop) {
    return (
      <ResponsiveFormLayoutContext.Provider value={isDesktop}>
        <Dialog open={open} onOpenChange={onOpenChange} modal={modal}>
          {children}
        </Dialog>
      </ResponsiveFormLayoutContext.Provider>
    )
  }
  return (
    <ResponsiveFormLayoutContext.Provider value={isDesktop}>
      <Drawer open={open} onOpenChange={onOpenChange} {...vaulDrawerProps}>
        {children}
      </Drawer>
    </ResponsiveFormLayoutContext.Provider>
  )
}

export function ResponsiveFormTrigger(props: DialogPrimitive.Trigger.Props) {
  const { render, children, ...rest } = props
  const isDesktop = useResponsiveFormIsDesktop()
  if (isDesktop) {
    return (
      <DialogTrigger render={render} {...rest}>
        {children}
      </DialogTrigger>
    )
  }
  if (!isValidElement(render)) {
    return null
  }
  return (
    <DrawerTrigger asChild>{cloneElement(render, {}, children)}</DrawerTrigger>
  )
}

export const previewDialogContentClassName = cn(
  "flex max-w-2xl flex-col gap-0 overflow-hidden p-0",
  SHEET_HEIGHT_FIT_CLASS,
  SHEET_MAX_HEIGHT_CLASS
)

export function PreviewDialogLayout({
  open,
  onOpenChange,
  title,
  description,
  titleClassName,
  children,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: ReactNode
  description?: ReactNode
  titleClassName?: string
  children: ReactNode
}) {
  const isDesktop = useLockedMediaQuery(FORM_DIALOG_DESKTOP_MEDIA, open)
  const vaulDrawerProps = useVaulDrawerRootProps()

  if (isDesktop) {
    return (
      <Dialog open={open} onOpenChange={onOpenChange}>
        <DialogContent className={previewDialogContentClassName}>
          <DialogHeader className="shrink-0 p-0">
            <DialogTitle className={titleClassName}>{title}</DialogTitle>
            {description != null ? (
              <DialogDescription>{description}</DialogDescription>
            ) : null}
          </DialogHeader>
          <div className="min-h-0 flex-1 p-0">{children}</div>
        </DialogContent>
      </Dialog>
    )
  }

  return (
    <Drawer open={open} onOpenChange={onOpenChange} {...vaulDrawerProps}>
      <DrawerContent className={cn(drawerChromeClassName)}>
        <ActionTooltip content="关闭弹窗" side="left">
          <DrawerClose asChild>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              className={drawerCloseButtonClassName}
            >
              <X />
              <span className="sr-only">关闭</span>
            </Button>
          </DrawerClose>
        </ActionTooltip>
        <DrawerHeader className={drawerHeaderShellClassName}>
          <DrawerTitle className={cn("font-heading", titleClassName)}>
            {title}
          </DrawerTitle>
          {description != null ? (
            <DrawerDescription>{description}</DrawerDescription>
          ) : null}
        </DrawerHeader>
        <div
          className={cn(
            drawerScrollBodyClassName,
            "pb-[env(safe-area-inset-bottom)]"
          )}
        >
          {children}
        </div>
      </DrawerContent>
    </Drawer>
  )
}

export function DialogLoadingSkeleton({
  variant,
  label = "正在加载内容",
}: {
  variant:
    | "application"
    | "version"
    | "schema"
    | "config"
    | "detail"
    | "raw"
    | "schema-preview"
    | "select"
  label?: string
}) {
  const fields =
    variant === "application"
      ? 5
      : variant === "version"
        ? 2
        : variant === "schema"
          ? 3
          : variant === "config"
            ? 5
            : 0
  const editorHeight =
    variant === "config"
      ? 240
      : variant === "schema"
        ? 280
        : variant === "raw"
          ? 480
          : variant === "schema-preview"
            ? 420
            : 0

  return (
    <div role="status" aria-label={label} aria-busy="true">
      <div aria-hidden="true" className="flex flex-col gap-4">
        {variant === "select" ? (
          <SkeletonBox width="100%" height="2.25rem" radius="0.375rem" />
        ) : null}
        {variant === "detail" ? (
          <>
            {[0, 1, 2].map((row) => (
              <SkeletonBox
                key={row}
                width={row === 1 ? "45%" : "60%"}
                height="1rem"
              />
            ))}
            <SkeletonBox
              width="100%"
              height="min(48dvh, 400px)"
              radius="0.375rem"
            />
          </>
        ) : null}
        {Array.from({ length: fields }, (_, index) => (
          <div key={index} className="flex flex-col gap-2">
            <SkeletonBox
              width={index % 2 ? "5rem" : "4rem"}
              height="0.875rem"
            />
            <SkeletonBox
              width="100%"
              height={
                editorHeight &&
                index === (variant === "schema" ? 1 : fields - 1)
                  ? editorHeight
                  : variant === "version" && index === 1
                    ? "5rem"
                    : "2.25rem"
              }
              radius="0.375rem"
            />
          </div>
        ))}
        {editorHeight && fields === 0 ? (
          <SkeletonBox width="100%" height={editorHeight} radius="0.375rem" />
        ) : null}
        {fields > 0 ? (
          <SkeletonBox width="100%" height="2.25rem" radius="0.375rem" />
        ) : null}
      </div>
    </div>
  )
}

export function PreviewDialogQueryBody({
  isPending,
  isError,
  error,
  fallbackMessage = "加载失败",
  loadingVariant = "detail",
  children,
}: {
  isPending: boolean
  isError: boolean
  error: unknown
  fallbackMessage?: string
  loadingVariant?: "detail" | "raw" | "schema-preview"
  children: ReactNode
}) {
  if (isPending) {
    return <DialogLoadingSkeleton variant={loadingVariant} />
  }
  if (isError) {
    return (
      <p className="text-sm text-destructive">
        {formatApiErrorMessage(error, fallbackMessage)}
      </p>
    )
  }
  return <>{children}</>
}

export function FormDialogEditGate({
  showError,
  error,
  errorFallback,
  showLoading,
  loadingSlot,
  loadingVariant,
  errorClassName,
  children,
}: {
  showError: boolean
  error: unknown
  errorFallback: string
  showLoading: boolean
  loadingSlot?: ReactNode
  loadingVariant: "application" | "version" | "schema" | "config"
  errorClassName?: string
  children: ReactNode
}) {
  if (showError) {
    return (
      <p className={cn("text-sm text-destructive", errorClassName)}>
        {formatApiErrorMessage(error, errorFallback)}
      </p>
    )
  }
  if (showLoading) {
    return (
      <>
        {loadingSlot ?? (
          <DialogLoadingSkeleton
            variant={loadingVariant}
            label="正在加载表单"
          />
        )}
      </>
    )
  }
  return <>{children}</>
}

export function FormDialogContent({
  className,
  title,
  description,
  descriptionClassName,
  children,
}: {
  className?: string
  title: ReactNode
  description?: ReactNode
  descriptionClassName?: string
  children: ReactNode
}) {
  const isDesktop = useResponsiveFormIsDesktop()

  if (isDesktop) {
    return (
      <DialogContent className={cn(formDialogDesktopClassName, className)}>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description != null ? (
            <DialogDescription className={descriptionClassName}>
              {description}
            </DialogDescription>
          ) : null}
        </DialogHeader>
        {children}
      </DialogContent>
    )
  }

  return (
    <DrawerContent className={cn(drawerChromeClassName, className)}>
      <ActionTooltip content="关闭弹窗" side="left">
        <DrawerClose asChild>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            className={drawerCloseButtonClassName}
          >
            <X />
            <span className="sr-only">关闭</span>
          </Button>
        </DrawerClose>
      </ActionTooltip>
      <DrawerHeader className={drawerHeaderShellClassName}>
        <DrawerTitle>{title}</DrawerTitle>
        {description != null ? (
          <DrawerDescription className={descriptionClassName}>
            {description}
          </DrawerDescription>
        ) : null}
      </DrawerHeader>
      <div className={formDrawerBodyClassName}>{children}</div>
    </DrawerContent>
  )
}

export function FormDialogSubmitButton({
  submitting,
  children,
  pendingLabel = "提交中…",
  disabled,
  className,
}: {
  submitting: boolean
  children: ReactNode
  pendingLabel?: ReactNode
  disabled?: boolean
  className?: string
}) {
  return (
    <Button
      type="submit"
      className={cn(
        "inline-flex w-full items-center justify-center gap-2",
        className
      )}
      disabled={disabled || submitting}
    >
      {submitting ? (
        <>
          <Spinner className="size-4" />
          {pendingLabel}
        </>
      ) : (
        children
      )}
    </Button>
  )
}
