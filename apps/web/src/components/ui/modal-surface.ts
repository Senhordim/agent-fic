/** Superfícies compartilhadas pelos modais (Sheet e AlertDialog). */
export const modalOverlayClass =
  "fixed inset-0 isolate z-50 bg-ink/40 supports-backdrop-filter:backdrop-blur-xs dark:bg-black/60";

/** Modal centralizado, fluido no mobile e limitado no desktop, com scroll interno em telas baixas. */
export const centeredModalClass =
  "fixed top-1/2 left-1/2 z-50 w-[calc(100vw-2rem)] max-h-[min(90dvh,calc(100dvh-2rem))] -translate-x-1/2 -translate-y-1/2 rounded-xl border bg-popover bg-clip-padding text-popover-foreground shadow-lg outline-none dark:shadow-none";
