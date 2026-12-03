"use client";

import { useRef, type ReactNode, type TouchEvent } from "react";
import {
	shellRailBackdropClass,
	shellRailColumnClass,
	shellRailTrackClass,
} from "@/components/layout/shell-rail/shell-rail-aside";

const SWIPE_THRESHOLD_PX = 48;
const SWIPE_HORIZONTAL_RATIO = 1.5;

type ShellRailTrackProps = {
	open: boolean;
	suppressMotion?: boolean;
	hideOnMobile?: boolean;
	rail: ReactNode;
	children: ReactNode;
	onOpen?: () => void;
	onClose?: () => void;
	className?: string;
};

/**
 * Rail track: renders a side-by-side column (`w-0` ↔ `--shell-rail-width`)
 * and supports horizontal swipe right/left on touch devices to show/hide the rail.
 */
export function ShellRailTrack({
	open,
	suppressMotion = false,
	hideOnMobile = false,
	rail,
	children,
	onOpen,
	onClose,
	className,
}: ShellRailTrackProps) {
	const swipeStartRef = useRef<{ x: number; y: number; ignore: boolean } | null>(null);

	const handleTouchStart = (event: TouchEvent<HTMLDivElement>) => {
		if (
			(hideOnMobile && window.matchMedia("(max-width: 767px)").matches) ||
			event.touches.length !== 1
		) {
			swipeStartRef.current = null;
			return;
		}
		const target = event.target as HTMLElement | null;
		const ignore = Boolean(target?.closest("nav[aria-label='Quick views'], [data-no-rail-swipe]"));
		const touch = event.touches[0];
		swipeStartRef.current = { x: touch.clientX, y: touch.clientY, ignore };
	};

	const handleTouchEnd = (event: TouchEvent<HTMLDivElement>) => {
		const start = swipeStartRef.current;
		swipeStartRef.current = null;
		if (!start || start.ignore || event.changedTouches.length !== 1) {
			return;
		}
		const touch = event.changedTouches[0];
		const dx = touch.clientX - start.x;
		const dy = touch.clientY - start.y;
		if (Math.abs(dx) < SWIPE_THRESHOLD_PX || Math.abs(dx) < Math.abs(dy) * SWIPE_HORIZONTAL_RATIO) {
			return;
		}
		if (dx > 0 && !open) {
			onOpen?.();
		} else if (dx < 0 && open) {
			onClose?.();
		}
	};

	return (
		<div
			className={shellRailTrackClass(className)}
			onTouchStart={handleTouchStart}
			onTouchEnd={handleTouchEnd}
		>
			<div
				aria-hidden="true"
				className={shellRailBackdropClass(open, suppressMotion)}
				onClick={onClose}
			/>
			<div
				className={
					hideOnMobile
						? `hidden md:block ${shellRailColumnClass(open, suppressMotion)}`
						: shellRailColumnClass(open, suppressMotion)
				}
			>
				{rail}
			</div>
			{!hideOnMobile && !open && onOpen ? (
				<button
					type="button"
					onClick={onOpen}
					aria-label="Show workspaces"
					className="absolute top-1/2 left-0 z-20 flex h-14 w-3.5 -translate-y-1/2 items-center justify-start pl-0.5 md:hidden"
				>
					<span className="h-8 w-1 rounded-full bg-muted-foreground/30 transition-colors active:bg-muted-foreground/60" />
				</button>
			) : null}
			{children}
		</div>
	);
}
