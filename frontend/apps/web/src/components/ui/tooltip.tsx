"use client";

import { Tooltip as TooltipPrimitive } from "@base-ui/react/tooltip";
import type { ComponentProps, ReactNode } from "react";
import { floatingPositionerDefaults } from "@/lib/floating-position";
import { cn } from "@/lib/utils";

export function TooltipProvider({
	children,
	delay = 400,
	closeDelay = 0,
}: TooltipPrimitive.Provider.Props) {
	return (
		<TooltipPrimitive.Provider delay={delay} closeDelay={closeDelay}>
			{children}
		</TooltipPrimitive.Provider>
	);
}

type TooltipProps = {
	children: ReactNode;
	open?: boolean;
	onOpenChange?: (open: boolean) => void;
};

export function Tooltip({ children, open, onOpenChange }: TooltipProps) {
	return (
		<TooltipPrimitive.Root open={open} onOpenChange={onOpenChange}>
			{children}
		</TooltipPrimitive.Root>
	);
}

type TooltipContentProps = {
	children: ReactNode;
	side?: ComponentProps<typeof TooltipPrimitive.Positioner>["side"];
	sideOffset?: number;
	className?: string;
};

export function TooltipContent({
	children,
	side = "right",
	sideOffset = 8,
	className,
}: TooltipContentProps) {
	const floating = floatingPositionerDefaults();
	return (
		<TooltipPrimitive.Portal>
			<TooltipPrimitive.Positioner {...floating} side={side} sideOffset={sideOffset}>
				<TooltipPrimitive.Popup
					className={cn(
						"z-[100] max-w-xs rounded-md border border-border bg-popover px-2.5 py-1.5 text-xs font-medium text-popover-foreground shadow-md outline-none",
						"transform-gpu will-change-[transform,opacity] origin-[var(--transform-origin)]",
						"transition-[transform,opacity] duration-100 ease-out data-[starting-style]:scale-[0.98] data-[starting-style]:opacity-0 data-[ending-style]:duration-75 data-[ending-style]:scale-[0.98] data-[ending-style]:opacity-0 motion-reduce:transition-none",
						className,
					)}
				>
					{children}
				</TooltipPrimitive.Popup>
			</TooltipPrimitive.Positioner>
		</TooltipPrimitive.Portal>
	);
}

type TooltipTriggerProps = TooltipPrimitive.Trigger.Props;

export function TooltipTrigger(props: TooltipTriggerProps) {
	return <TooltipPrimitive.Trigger {...props} />;
}
