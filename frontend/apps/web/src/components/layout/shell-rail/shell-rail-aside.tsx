import { cn } from "@/lib/utils";

export type ShellRailChromeState = "open" | "closed";

export function shellRailChromeState(open: boolean): ShellRailChromeState {
	return open ? "open" : "closed";
}

const shellRailMotion =
	"duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none";

/** Top bar + rail column share one `bg-shell-rail` surface (avoids a hairline between flex siblings). */
export function shellChromeBodyClass(className?: string) {
	return cn("flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden bg-shell-rail", className);
}

export function shellRailTrackClass(className?: string) {
	return cn("relative flex min-h-0 min-w-0 flex-1 overflow-hidden", className);
}

/**
 * Mobile (< md): GPU-composited slide-over drawer (`translateX`, zero layout reflow).
 * Desktop (>= md): static flex column (`w-0` <-> `--shell-rail-width`).
 */
export function shellRailColumnClass(open: boolean, suppressMotion = false) {
	return cn(
		"absolute inset-y-0 left-0 z-40 h-full min-h-0 w-[var(--shell-rail-width)] shrink-0 overflow-hidden",
		"transform-gpu will-change-transform [contain:layout_paint] transition-transform",
		shellRailMotion,
		open ? "translate-x-0 pointer-events-auto" : "-translate-x-full pointer-events-none",
		"md:static md:z-auto md:will-change-auto md:[contain:none] md:translate-x-0 md:pointer-events-auto md:transition-[width] md:duration-200 md:ease-[cubic-bezier(0.22,1,0.36,1)]",
		open ? "md:w-[var(--shell-rail-width)]" : "md:w-0",
		suppressMotion && "transition-none md:transition-none",
	);
}

export function shellRailBackdropClass(open: boolean, suppressMotion = false) {
	return cn(
		"absolute inset-0 z-30 bg-black/40 will-change-[opacity] transition-opacity duration-200 ease-out md:hidden motion-reduce:transition-none",
		open ? "opacity-100 pointer-events-auto" : "opacity-0 pointer-events-none",
		suppressMotion && "transition-none",
	);
}

/** `group/rail` on the aside — inner rows use `shellRailAsideInnerClass`. */
export function shellRailAsideClass(className?: string) {
	return cn(
		"group/rail flex h-full min-h-0 w-[var(--shell-rail-width)] flex-col justify-between gap-3 overflow-x-hidden overflow-y-auto overscroll-contain bg-shell-rail pt-[calc(0.75rem+env(safe-area-inset-top))] pb-[calc(0.75rem+env(safe-area-inset-bottom))] md:pt-3 md:pb-20 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden",
		"transition-[visibility]",
		shellRailMotion,
		"data-[state=open]:visible",
		"data-[state=closed]:pointer-events-none data-[state=closed]:invisible data-[state=closed]:delay-200",
		className,
	);
}

export function shellRailAsideInnerClass(className?: string) {
	return cn(
		"flex flex-col items-center gap-2 px-[var(--shell-rail-row-inset)]",
		"motion-reduce:transition-none md:transition-[opacity,transform] md:duration-150 md:ease-[cubic-bezier(0.22,1,0.36,1)] md:group-data-[state=closed]/rail:-translate-x-2 md:group-data-[state=closed]/rail:opacity-0",
		className,
	);
}

/** Main workspace surface: top rule always; left + rounded TL on desktop only when the icon rail is open. */
export function shellMainPaneChromeClass(railOpen: boolean, className?: string) {
	return cn(
		"border-t border-shell-rail-border bg-chat-surface rounded-tl-none border-l-0 md:transition-[border-radius,border-color] md:duration-200 md:ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none",
		railOpen ? "md:rounded-tl-xl md:border-l" : "md:rounded-tl-none md:border-l-0",
		className,
	);
}
