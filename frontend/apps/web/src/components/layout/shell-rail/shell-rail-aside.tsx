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
 * Static flex column (`w-0` <-> `--shell-rail-width`) across all viewports.
 */
export function shellRailColumnClass(open: boolean, suppressMotion = false) {
	return cn(
		"static h-full min-h-0 shrink-0 overflow-hidden transition-[width] duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none",
		open ? "w-[var(--shell-rail-width)]" : "w-0",
		suppressMotion && "transition-none",
	);
}

export function shellRailBackdropClass(open: boolean, suppressMotion = false) {
	void open;
	void suppressMotion;
	return "hidden";
}

/** `group/rail` on the aside — inner rows use `shellRailAsideInnerClass`. */
export function shellRailAsideClass(className?: string) {
	return cn(
		"group/rail flex h-full min-h-0 w-[var(--shell-rail-width)] flex-col justify-between gap-3 overflow-x-hidden overflow-y-auto overscroll-contain bg-shell-rail pt-[calc(0.75rem+env(safe-area-inset-top))] pb-[calc(4.75rem+env(safe-area-inset-bottom))] md:pt-3 md:pb-20 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden",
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
		"transition-[opacity,transform] duration-150 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none group-data-[state=closed]/rail:-translate-x-2 group-data-[state=closed]/rail:opacity-0",
		className,
	);
}

/** Main workspace surface: top rule on md+; left border + rounded TL on md+ only when the icon rail is open. */
export function shellMainPaneChromeClass(railOpen: boolean, className?: string) {
	return cn(
		"border-t border-shell-rail-border bg-chat-surface rounded-tl-none border-l-0 md:transition-[border-radius,border-color] md:duration-200 md:ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none",
		railOpen ? "md:rounded-tl-xl md:border-l" : "md:rounded-tl-none md:border-l-0",
		className,
	);
}
