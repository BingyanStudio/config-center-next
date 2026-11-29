import * as React from "react"
import { Drawer as DrawerPrimitive } from "vaul"

import { cn } from "~/lib/utils"

const DrawerViewportContext = React.createContext(false)

function Drawer({
  container,
  direction = "bottom",
  repositionInputs,
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Root>) {
  const fitViewport =
    direction === "bottom" && !container && repositionInputs === undefined
  return (
    <DrawerViewportContext.Provider value={fitViewport}>
      <DrawerPrimitive.Root
        data-slot="drawer"
        container={container}
        direction={direction}
        repositionInputs={repositionInputs ?? !fitViewport}
        {...props}
      />
    </DrawerViewportContext.Provider>
  )
}

function DrawerTrigger({
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Trigger>) {
  return <DrawerPrimitive.Trigger data-slot="drawer-trigger" {...props} />
}

function DrawerPortal({
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Portal>) {
  return <DrawerPrimitive.Portal data-slot="drawer-portal" {...props} />
}

function DrawerClose({
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Close>) {
  return <DrawerPrimitive.Close data-slot="drawer-close" {...props} />
}

function DrawerOverlay({
  className,
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Overlay>) {
  return (
    <DrawerPrimitive.Overlay
      data-slot="drawer-overlay"
      className={cn(
        "fixed inset-0 isolate z-50 bg-black/20 supports-backdrop-filter:backdrop-blur-[2px]",
        "data-[state=open]:animate-in data-[state=open]:fade-in-0",
        "data-[state=closed]:animate-out data-[state=closed]:fade-out-0",
        "data-[state=closed]:duration-200 data-[state=open]:duration-200",
        "motion-reduce:duration-0",
        className
      )}
      {...props}
    />
  )
}

function DrawerContent({
  className,
  children,
  ref,
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Content>) {
  const fitViewport = React.useContext(DrawerViewportContext)
  const [content, setContent] = React.useState<HTMLDivElement | null>(null)
  React.useImperativeHandle(ref, () => content!, [content])

  React.useEffect(() => {
    const viewport = window.visualViewport
    if (!fitViewport || !content || !viewport) return

    const syncViewport = () => {
      // A soft keyboard can both shrink and pan the visual viewport.
      if (viewport.scale !== 1 || viewport.height >= window.innerHeight) {
        content.style.removeProperty("--drawer-viewport-bottom")
        content.style.removeProperty("--drawer-viewport-height")
        return
      }

      const bottom = Math.max(
        0,
        window.innerHeight - viewport.height - viewport.offsetTop
      )
      content.style.setProperty("--drawer-viewport-bottom", `${bottom}px`)
      content.style.setProperty(
        "--drawer-viewport-height",
        `${viewport.height}px`
      )
    }

    syncViewport()
    viewport.addEventListener("resize", syncViewport)
    viewport.addEventListener("scroll", syncViewport)
    return () => {
      viewport.removeEventListener("resize", syncViewport)
      viewport.removeEventListener("scroll", syncViewport)
      content.style.removeProperty("--drawer-viewport-bottom")
      content.style.removeProperty("--drawer-viewport-height")
    }
  }, [content, fitViewport])

  return (
    <DrawerPortal data-slot="drawer-portal">
      <DrawerOverlay />
      <DrawerPrimitive.Content
        ref={setContent}
        data-slot="drawer-content"
        className={cn(
          "group/drawer-content fixed z-50 flex h-auto min-h-0 flex-col overflow-hidden bg-background text-sm text-foreground shadow-xs outline-none",
          "data-[vaul-custom-container=true]:absolute",
          "data-[vaul-drawer-direction=bottom]:inset-x-0 data-[vaul-drawer-direction=bottom]:bottom-[var(--drawer-viewport-bottom,0px)] data-[vaul-drawer-direction=bottom]:max-h-[min(90dvh,920px,var(--drawer-viewport-height,100dvh))] data-[vaul-drawer-direction=bottom]:rounded-t-lg data-[vaul-drawer-direction=bottom]:border-t data-[vaul-custom-container=true]:data-[vaul-drawer-direction=bottom]:max-h-[min(90dvh,calc(100dvh-var(--topbar-height)-0.5rem),920px)]",
          "data-[vaul-drawer-direction=top]:inset-x-0 data-[vaul-drawer-direction=top]:top-0 data-[vaul-drawer-direction=top]:max-h-[min(90dvh,920px)] data-[vaul-drawer-direction=top]:rounded-b-lg data-[vaul-drawer-direction=top]:border-b data-[vaul-custom-container=true]:data-[vaul-drawer-direction=top]:max-h-[min(90dvh,calc(100dvh-var(--topbar-height)-0.5rem),920px)]",
          "data-[vaul-drawer-direction=left]:inset-y-0 data-[vaul-drawer-direction=left]:left-0 data-[vaul-drawer-direction=left]:w-3/4 data-[vaul-drawer-direction=left]:rounded-r-lg data-[vaul-drawer-direction=left]:border-r data-[vaul-drawer-direction=left]:sm:max-w-sm",
          "data-[vaul-drawer-direction=right]:inset-y-0 data-[vaul-drawer-direction=right]:right-0 data-[vaul-drawer-direction=right]:w-3/4 data-[vaul-drawer-direction=right]:rounded-l-lg data-[vaul-drawer-direction=right]:border-l data-[vaul-drawer-direction=right]:sm:max-w-sm",
          className
        )}
        {...props}
      >
        <DrawerPrimitive.Handle
          preventCycle
          className="mx-auto mt-2 mb-0 hidden h-1 w-10 shrink-0 rounded-full bg-muted-foreground/35 group-data-[vaul-drawer-direction=bottom]/drawer-content:block"
        />
        {children}
      </DrawerPrimitive.Content>
    </DrawerPortal>
  )
}

function DrawerHeader({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="drawer-header"
      className={cn(
        "flex flex-col gap-0.5 p-4 group-data-[vaul-drawer-direction=bottom]/drawer-content:text-center group-data-[vaul-drawer-direction=top]/drawer-content:text-center md:gap-0.5 md:text-left",
        className
      )}
      {...props}
    />
  )
}

function DrawerFooter({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="drawer-footer"
      className={cn(
        "mt-auto flex shrink-0 flex-col gap-2 p-4 pb-[max(1rem,env(safe-area-inset-bottom))]",
        className
      )}
      {...props}
    />
  )
}

function DrawerTitle({
  className,
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Title>) {
  return (
    <DrawerPrimitive.Title
      data-slot="drawer-title"
      className={cn(
        "font-heading text-base font-medium text-foreground",
        className
      )}
      {...props}
    />
  )
}

function DrawerDescription({
  className,
  ...props
}: React.ComponentProps<typeof DrawerPrimitive.Description>) {
  return (
    <DrawerPrimitive.Description
      data-slot="drawer-description"
      className={cn("text-sm text-muted-foreground", className)}
      {...props}
    />
  )
}

export {
  Drawer,
  DrawerPortal,
  DrawerOverlay,
  DrawerTrigger,
  DrawerClose,
  DrawerContent,
  DrawerHeader,
  DrawerFooter,
  DrawerTitle,
  DrawerDescription,
}
