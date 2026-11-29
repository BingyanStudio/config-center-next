/** Shared visual states for text-entry controls. */
export const textControlStyles =
  "rounded-sm border border-input bg-transparent text-base transition-colors outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 disabled:cursor-not-allowed disabled:bg-input/40 disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-2 aria-invalid:ring-destructive/20 md:text-sm dark:bg-input/20 dark:disabled:bg-input/60 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/30"

/** Shared Base UI dialog backdrop and heading styles. */
export const dialogOverlayStyles =
  "fixed inset-0 isolate z-50 bg-black/20 supports-backdrop-filter:backdrop-blur-[2px] transition-opacity duration-150 ease-out motion-reduce:duration-0 data-starting-style:opacity-0 data-ending-style:opacity-0"

export const dialogTitleStyles =
  "font-heading text-base leading-snug font-medium tracking-tight"

/** Shared, reduced-motion-aware press feedback for interactive controls. */
export const pressFeedback =
  "transition-[color,background-color,border-color,box-shadow,scale] duration-200 ease-[cubic-bezier(0.2,0,0,1)] motion-safe:active:scale-[0.985] motion-safe:active:duration-75 motion-reduce:transition-none"
