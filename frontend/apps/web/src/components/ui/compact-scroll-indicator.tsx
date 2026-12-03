"use client";

import { useEffect, useRef, useState } from "react";
import { cn } from "@/lib/utils";

const IDLE_HIDE_MS = 900;
const TRACK_INSET_PX = 8;

type CompactScrollIndicatorProps = {
	scrollElement: HTMLDivElement | null;
	className?: string;
};

/**
 * Mobile & tablet (`< lg`) static-height overlay scroll indicator.
 * Avoids Chromium's stretched full-height `::-webkit-scrollbar-thumb` on short-to-medium lists
 * while auto-fading when idle like native iOS/Android scroll indicators.
 */
export function CompactScrollIndicator({ scrollElement, className }: CompactScrollIndicatorProps) {
	const thumbRef = useRef<HTMLDivElement | null>(null);
	const hideTimerRef = useRef<number | null>(null);
	const [visible, setVisible] = useState(false);

	useEffect(() => {
		if (!scrollElement) {
			return;
		}
		const desktopMql = window.matchMedia("(min-width: 1024px)");
		if (desktopMql.matches) {
			return;
		}

		let rafId: number | null = null;

		const updateThumb = () => {
			rafId = null;
			const thumbEl = thumbRef.current;
			if (!thumbEl) {
				return;
			}
			const { scrollTop, scrollHeight, clientHeight } = scrollElement;
			const maxScroll = scrollHeight - clientHeight;
			if (maxScroll <= 2) {
				setVisible(false);
				return;
			}
			const thumbHeight = thumbEl.offsetHeight || 36;
			const trackHeight = Math.max(0, clientHeight - TRACK_INSET_PX * 2 - thumbHeight);
			const progress = Math.min(1, Math.max(0, scrollTop / maxScroll));
			const y = TRACK_INSET_PX + progress * trackHeight;
			thumbEl.style.transform = `translate3d(0, ${y}px, 0)`;
		};

		const onScroll = () => {
			if (desktopMql.matches) {
				return;
			}
			const { scrollHeight, clientHeight } = scrollElement;
			if (scrollHeight - clientHeight <= 2) {
				setVisible(false);
				return;
			}
			setVisible(true);
			if (rafId === null) {
				rafId = window.requestAnimationFrame(updateThumb);
			}
			if (hideTimerRef.current !== null) {
				window.clearTimeout(hideTimerRef.current);
			}
			hideTimerRef.current = window.setTimeout(() => {
				hideTimerRef.current = null;
				setVisible(false);
			}, IDLE_HIDE_MS);
		};

		scrollElement.addEventListener("scroll", onScroll, { passive: true });
		return () => {
			scrollElement.removeEventListener("scroll", onScroll);
			if (rafId !== null) {
				window.cancelAnimationFrame(rafId);
			}
			if (hideTimerRef.current !== null) {
				window.clearTimeout(hideTimerRef.current);
				hideTimerRef.current = null;
			}
		};
	}, [scrollElement]);

	return (
		<div
			aria-hidden
			className={cn(
				"pointer-events-none absolute inset-y-0 right-0.5 z-20 w-[3px] md:right-1 md:w-1 lg:hidden",
				className,
			)}
		>
			<div
				ref={thumbRef}
				className={cn(
					"h-9 w-full rounded-full bg-[var(--scrollbar-thumb-hover)] transition-opacity duration-200 md:h-11",
					visible ? "opacity-100" : "opacity-0",
				)}
			/>
		</div>
	);
}
