import { cn } from "@/lib/utils";

/** Horizontal inset for header + nav. */
export const SIDEBAR_INSET_X = "px-3.5";

export function sidebarRowLabelClass(unread?: boolean) {
	return unread ? "font-semibold text-sidebar-foreground" : "font-medium text-muted-foreground";
}

export const sidebarRowShellClass =
	"group/row relative flex h-12 min-h-12 items-center rounded-md transition-colors hover:bg-sidebar-accent md:h-[36px] md:min-h-[36px]";

export function sidebarRowMoreRailClass(menuOpen: boolean) {
	return cn(
		"absolute top-0 right-0 z-[1] flex h-full w-8 items-center justify-end pr-0.5 opacity-0 transition-opacity group-hover/row:opacity-100",
		menuOpen && "opacity-100",
	);
}

export const sidebarRowPersistentActionClass =
	"absolute top-0 right-0 z-[1] flex h-full w-8 items-center justify-end pr-0.5";

export const sidebarRowInnerButtonClass =
	"flex h-12 min-h-12 w-full min-w-0 items-center gap-2.5 rounded-md px-2 md:h-[36px] md:min-h-[36px] md:gap-2 md:px-1.5";

/** Category header: same row height, chevron flush left (items indent via nested list). */
export const sidebarCategoryInnerButtonClass =
	"flex h-12 min-h-12 w-full min-w-0 flex-1 items-center gap-1 rounded-md pl-0.5 pr-8 md:h-[36px] md:min-h-[36px]";

export const sidebarRowTextClass = "truncate text-base md:text-sm";

export const sidebarNestedListClass = "flex flex-col gap-0 md:pl-2.5";
