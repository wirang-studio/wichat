"use client";

import type { ComponentType } from "react";
import { cn } from "@/lib/utils";

export type QuickViewStripIcon = ComponentType<{
	className?: string;
	strokeWidth?: number;
	"aria-hidden"?: boolean;
}>;

export type QuickViewStripItem = {
	id: string;
	menuId: string;
	label: string;
	icon: QuickViewStripIcon;
	selected?: boolean;
	badgeCount?: number;
	onSelect?: () => void;
};

type MobileQuickViewsStripProps = {
	items: readonly QuickViewStripItem[];
	className?: string;
};

/** Mobile (< md) horizontal scrollable quick-view card buttons. */
export function MobileQuickViewsStrip({ items, className }: MobileQuickViewsStripProps) {
	return (
		<nav
			aria-label="Quick views"
			className={cn(
				"flex gap-1.5 overflow-x-auto px-3 pt-2 pb-1 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden md:hidden",
				className,
			)}
		>
			{items.map((item) => {
				const Icon = item.icon;
				const badge =
					item.badgeCount && item.badgeCount > 0
						? item.badgeCount > 99
							? "99+"
							: String(item.badgeCount)
						: null;

				return (
					<button
						key={item.id}
						type="button"
						aria-current={item.selected ? "page" : undefined}
						onClick={item.onSelect}
						className={cn(
							"relative flex min-h-[60px] min-w-[68px] shrink-0 flex-col items-center justify-center gap-1.5 rounded-xl bg-sidebar-accent px-2 py-2 text-sidebar-foreground transition active:scale-[0.97]",
							item.selected && "bg-shell-rail-action-hover font-semibold",
						)}
					>
						{badge ? (
							<span className="absolute top-1 right-1 inline-flex min-w-[16px] items-center justify-center rounded-full bg-primary px-1 py-px text-[10px] leading-none font-semibold text-primary-foreground">
								{badge}
							</span>
						) : null}
						<Icon className="size-[17px] shrink-0 text-foreground" strokeWidth={1.85} aria-hidden />
						<span className="max-w-full truncate text-[11px] leading-none font-medium tracking-tight text-sidebar-foreground">
							{item.label}
						</span>
					</button>
				);
			})}
		</nav>
	);
}
