"use client";

import { Select as SelectPrimitive } from "@base-ui/react/select";
import { Check, ChevronDown } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { floatingPositionerDefaults } from "@/lib/floating-position";
import { cn } from "@/lib/utils";

const floating = floatingPositionerDefaults();

export const Select = SelectPrimitive.Root;
export const SelectGroup = SelectPrimitive.Group;

type SelectValueProps = ComponentProps<typeof SelectPrimitive.Value>;

export function SelectValue({ className, ...props }: SelectValueProps) {
	return (
		<SelectPrimitive.Value
			data-slot="select-value"
			className={cn("truncate data-[placeholder]:text-placeholder-foreground", className)}
			{...props}
		/>
	);
}

type SelectTriggerProps = ComponentProps<typeof SelectPrimitive.Trigger> & {
	size?: "default" | "sm";
	iconClassName?: string;
};

export function SelectTrigger({
	className,
	size = "default",
	iconClassName,
	children,
	...props
}: SelectTriggerProps) {
	return (
		<SelectPrimitive.Trigger
			data-slot="select-trigger"
			data-size={size}
			className={cn(
				"flex w-full items-center justify-between gap-1.5 text-left outline-none select-none disabled:cursor-not-allowed disabled:opacity-50",
				"data-[popup-open]:border-foreground/20",
				className,
			)}
			{...props}
		>
			{children}
			<SelectPrimitive.Icon
				render={
					<ChevronDown
						className={cn(
							"shrink-0 text-muted-foreground transition-transform duration-200 [[data-popup-open]_&]:rotate-180",
							size === "sm" ? "size-3.5" : "size-4",
							iconClassName,
						)}
					/>
				}
			/>
		</SelectPrimitive.Trigger>
	);
}

type SelectContentProps = {
	children: ReactNode;
	side?: ComponentProps<typeof SelectPrimitive.Positioner>["side"];
	align?: ComponentProps<typeof SelectPrimitive.Positioner>["align"];
	sideOffset?: number;
	alignItemWithTrigger?: boolean;
	className?: string;
	listClassName?: string;
};

export function SelectContent({
	children,
	side = "bottom",
	align = "start",
	sideOffset = 4,
	alignItemWithTrigger = false,
	className,
	listClassName,
}: SelectContentProps) {
	return (
		<SelectPrimitive.Portal>
			<SelectPrimitive.Positioner
				{...floating}
				side={side}
				align={align}
				sideOffset={sideOffset}
				alignItemWithTrigger={alignItemWithTrigger}
				className="z-[90] outline-none"
			>
				<SelectPrimitive.Popup
					data-slot="select-content"
					className={cn(
						"w-[var(--anchor-width)] min-w-[var(--anchor-width)] overflow-hidden rounded-xl border border-border bg-popover text-popover-foreground shadow-elevated-lg outline-none",
						"transform-gpu will-change-[transform,opacity] origin-[var(--transform-origin)]",
						"transition-[transform,opacity] duration-100 ease-out data-[starting-style]:scale-[0.98] data-[starting-style]:opacity-0 data-[ending-style]:duration-75 data-[ending-style]:scale-[0.98] data-[ending-style]:opacity-0 motion-reduce:transition-none",
						className,
					)}
				>
					<SelectPrimitive.List
						data-slot="select-list"
						className={cn(
							"thin-scroll max-h-[min(15rem,50dvh)] overflow-y-auto p-1",
							listClassName,
						)}
					>
						{children}
					</SelectPrimitive.List>
				</SelectPrimitive.Popup>
			</SelectPrimitive.Positioner>
		</SelectPrimitive.Portal>
	);
}

type SelectItemProps = ComponentProps<typeof SelectPrimitive.Item>;

export function SelectItem({ className, children, ...props }: SelectItemProps) {
	return (
		<SelectPrimitive.Item
			data-slot="select-item"
			className={cn(
				"relative flex w-full cursor-default select-none items-center justify-between gap-2 rounded-lg px-2.5 py-1.5 text-sm text-muted-foreground outline-none transition-colors",
				"data-[highlighted]:bg-foreground/[0.08] data-[highlighted]:text-foreground",
				"data-[selected]:bg-foreground/[0.06] data-[selected]:font-medium data-[selected]:text-foreground",
				"data-[disabled]:pointer-events-none data-[disabled]:opacity-50",
				className,
			)}
			{...props}
		>
			<SelectPrimitive.ItemText className="min-w-0 truncate">{children}</SelectPrimitive.ItemText>
			<SelectPrimitive.ItemIndicator className="flex shrink-0 items-center justify-center text-foreground">
				<Check className="size-3.5" />
			</SelectPrimitive.ItemIndicator>
		</SelectPrimitive.Item>
	);
}

type SelectLabelProps = ComponentProps<typeof SelectPrimitive.GroupLabel>;

export function SelectLabel({ className, ...props }: SelectLabelProps) {
	return (
		<SelectPrimitive.GroupLabel
			data-slot="select-label"
			className={cn("px-2.5 py-1.5 text-xs font-medium text-muted-foreground", className)}
			{...props}
		/>
	);
}

type SelectSeparatorProps = ComponentProps<typeof SelectPrimitive.Separator>;

export function SelectSeparator({ className, ...props }: SelectSeparatorProps) {
	return (
		<SelectPrimitive.Separator
			data-slot="select-separator"
			className={cn("my-1 h-px bg-border/70", className)}
			{...props}
		/>
	);
}
