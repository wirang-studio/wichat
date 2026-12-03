"use client";

import { X } from "lucide-react";
import {
	Children,
	type ReactNode,
	type TouchEvent,
	useCallback,
	useEffect,
	useLayoutEffect,
	useRef,
	useState,
} from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { authCardInsetXClass, groupOnboardingCardShellClass } from "@/lib/form-field-styles";
import { cn } from "@/lib/utils";

export const wichatDialogTitleClass =
	"text-pretty text-xl font-bold tracking-tight text-foreground sm:text-2xl";

export const wichatDialogSubtitleClass = "text-sm leading-relaxed text-muted-foreground";

const wichatDialogCloseButtonClass =
	"absolute top-3.5 right-3.5 z-20 flex size-9 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-foreground/5 hover:text-foreground md:top-4 md:right-4";

const SHEET_DISMISS_THRESHOLD_PX = 84;
const SHEET_EXIT_DURATION_MS = 180;

const shellStepMotionClass =
	"duration-[var(--shell-rail-motion-duration)] ease-[var(--shell-rail-motion-ease)] motion-reduce:transition-none";

type WiChatDialogProps = {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	/** Element id for `aria-labelledby` on the dialog panel. */
	titleId?: string;
	closeLabel?: string;
	children: ReactNode;
	className?: string;
	/** Stack above group settings overlay (`z-[60]`). */
	elevated?: boolean;
	/** Render as a full-screen sheet on mobile (`< md`) instead of a bottom sheet. */
	mobileFullScreen?: boolean;
};

export function WiChatDialog({
	open,
	onOpenChange,
	titleId,
	closeLabel,
	children,
	className,
	elevated,
	mobileFullScreen = false,
}: WiChatDialogProps) {
	const { t } = useTranslation();
	const label = closeLabel ?? t("dialog.close");
	const [dragY, setDragY] = useState(0);
	const [isClosing, setIsClosing] = useState(false);
	const dragStartRef = useRef<{ y: number; time: number } | null>(null);
	const closeTimerRef = useRef<number | null>(null);

	const closeDialog = useCallback(() => {
		if (isClosing) return;
		const isMobile =
			typeof window !== "undefined" && window.matchMedia("(max-width: 767px)").matches;
		if (!isMobile) {
			setDragY(0);
			dragStartRef.current = null;
			onOpenChange(false);
			return;
		}
		setIsClosing(true);
		closeTimerRef.current = window.setTimeout(() => {
			closeTimerRef.current = null;
			setIsClosing(false);
			setDragY(0);
			dragStartRef.current = null;
			onOpenChange(false);
		}, SHEET_EXIT_DURATION_MS);
	}, [isClosing, onOpenChange]);

	useEffect(() => {
		return () => {
			if (closeTimerRef.current !== null) {
				window.clearTimeout(closeTimerRef.current);
			}
		};
	}, []);

	useEffect(() => {
		if (!open) {
			return;
		}
		const onKeyDown = (event: KeyboardEvent) => {
			if (event.key === "Escape") {
				closeDialog();
			}
		};
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, [open, closeDialog]);

	if (!open) {
		return null;
	}

	const handleHandleTouchStart = (event: TouchEvent<HTMLDivElement>) => {
		if (event.touches.length !== 1) return;
		dragStartRef.current = { y: event.touches[0].clientY, time: Date.now() };
	};

	const handleHandleTouchMove = (event: TouchEvent<HTMLDivElement>) => {
		const start = dragStartRef.current;
		if (!start || event.touches.length !== 1) return;
		const dy = Math.max(0, event.touches[0].clientY - start.y);
		setDragY(dy);
	};

	const handleHandleTouchEnd = () => {
		const start = dragStartRef.current;
		dragStartRef.current = null;
		if (!start) return;
		const elapsed = Math.max(1, Date.now() - start.time);
		const velocity = dragY / elapsed;
		if (dragY >= SHEET_DISMISS_THRESHOLD_PX || (dragY > 24 && velocity > 0.45)) {
			closeDialog();
			return;
		}
		setDragY(0);
	};

	return (
		<div
			className={cn(
				"fixed inset-0 flex items-end justify-center p-0 md:items-center md:p-6",
				elevated ? "z-[70]" : "z-50",
			)}
		>
			<button
				type="button"
				className={cn(
					"absolute inset-0 bg-black/50 transition-opacity duration-[180ms] ease-out animate-[wichat-backdrop-in_180ms_ease-out] motion-reduce:animate-none motion-reduce:transition-none",
					isClosing && "opacity-0",
				)}
				aria-label={label}
				onClick={closeDialog}
			/>
			<div
				role="dialog"
				aria-modal="true"
				aria-labelledby={titleId}
				style={
					!isClosing && dragY > 0
						? { transform: `translate3d(0, ${dragY}px, 0)`, transition: "none" }
						: undefined
				}
				className={cn(
					groupOnboardingCardShellClass,
					"relative z-10 flex w-full max-w-none flex-col overflow-hidden transform-gpu will-change-transform transition-transform duration-[180ms] ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:animate-none motion-reduce:transition-none md:h-auto md:min-h-0 md:max-h-[90dvh] md:max-w-lg md:rounded-2xl md:border md:py-7 md:will-change-auto md:animate-none md:transition-none",
					mobileFullScreen
						? "h-[100dvh] max-h-[100dvh] rounded-none border-0 pt-[calc(3.5rem+env(safe-area-inset-top))] pb-[calc(1.5rem+env(safe-area-inset-bottom))]"
						: "h-auto min-h-0 max-h-[90dvh] rounded-t-2xl rounded-b-none border-x-0 border-b-0 pt-2 pb-[calc(1rem+env(safe-area-inset-bottom))]",
					isClosing
						? "translate-y-full animate-none"
						: "animate-[wichat-sheet-in_220ms_cubic-bezier(0.22,1,0.36,1)]",
					className,
				)}
			>
				{!mobileFullScreen ? (
					<div
						onTouchStart={handleHandleTouchStart}
						onTouchMove={handleHandleTouchMove}
						onTouchEnd={handleHandleTouchEnd}
						className="flex w-full shrink-0 touch-none items-center justify-center pt-1 pb-2.5 md:hidden"
					>
						<span className="h-1 w-9 rounded-full bg-muted-foreground/30" aria-hidden />
					</div>
				) : null}
				<button
					type="button"
					className={cn(
						wichatDialogCloseButtonClass,
						mobileFullScreen &&
							"top-[calc(1rem+env(safe-area-inset-top))] right-4 md:top-4 md:right-4",
					)}
					aria-label={label}
					onClick={closeDialog}
				>
					<X className="size-5" strokeWidth={2} aria-hidden />
				</button>
				{children}
			</div>
		</div>
	);
}

type WiChatDialogStepCarouselProps = {
	activeIndex: number;
	children: ReactNode;
	className?: string;
	fullHeightOnMobile?: boolean;
};

/** Horizontal slide only; height = active step (instant snap, no animation) so the card re-centers in the viewport. */
export function WiChatDialogStepCarousel({
	activeIndex,
	children,
	className,
	fullHeightOnMobile = false,
}: WiChatDialogStepCarouselProps) {
	const panels = Children.toArray(children);
	const count = panels.length;
	const safeIndex = count === 0 ? 0 : Math.min(Math.max(activeIndex, 0), count - 1);
	const trackWidthPercent = count * 100;
	const panelWidthPercent = count === 0 ? 100 : 100 / count;
	const translatePercent = safeIndex * panelWidthPercent;

	const carouselRef = useRef<HTMLDivElement | null>(null);
	const panelRefs = useRef<(HTMLDivElement | null)[]>([]);
	const [sizeState, setSizeState] = useState<{
		height: number | undefined;
		maxHeight: number | undefined;
	}>({ height: undefined, maxHeight: undefined });

	const snapActiveHeight = useCallback(() => {
		const el = panelRefs.current[safeIndex];
		if (!el) {
			return;
		}

		const raw = Math.ceil(el.getBoundingClientRect().height);
		if (raw <= 0) {
			return;
		}

		const dialogEl = carouselRef.current?.closest('[role="dialog"]') as HTMLElement | null;
		const dialogStyle = dialogEl ? getComputedStyle(dialogEl) : null;
		const padY = dialogStyle
			? parseFloat(dialogStyle.paddingTop) + parseFloat(dialogStyle.paddingBottom)
			: 72;
		const maxPx = Math.max(200, Math.floor(window.innerHeight * 0.9) - padY);
		const nextHeight = Math.min(raw, maxPx);
		setSizeState((prev) =>
			prev.height === nextHeight && prev.maxHeight === maxPx
				? prev
				: { height: nextHeight, maxHeight: maxPx },
		);
	}, [safeIndex]);

	useLayoutEffect(() => {
		snapActiveHeight();
	}, [snapActiveHeight, count]);

	useLayoutEffect(() => {
		const el = panelRefs.current[safeIndex];
		if (!el) {
			return;
		}

		const ro = new ResizeObserver(() => snapActiveHeight());
		ro.observe(el);

		const onWindowResize = () => snapActiveHeight();
		window.addEventListener("resize", onWindowResize);

		return () => {
			ro.disconnect();
			window.removeEventListener("resize", onWindowResize);
		};
	}, [safeIndex, count, snapActiveHeight]);

	return (
		<div
			ref={carouselRef}
			className={cn(
				"min-h-0 w-full shrink overflow-hidden",
				fullHeightOnMobile && "max-md:!h-auto max-md:flex-1",
				className,
			)}
			style={sizeState.height === undefined ? undefined : { height: sizeState.height }}
		>
			<div
				className={cn(
					"flex items-start transition-transform",
					shellStepMotionClass,
					fullHeightOnMobile && "max-md:h-full max-md:items-stretch",
				)}
				style={{
					width: `${trackWidthPercent}%`,
					transform: `translateX(-${translatePercent}%)`,
				}}
			>
				{panels.map((panel, index) => (
					<div
						key={index}
						ref={(node) => {
							panelRefs.current[index] = node;
						}}
						className={cn(
							"flex min-w-0 shrink-0 flex-col",
							fullHeightOnMobile && "max-md:h-full max-md:!max-h-none",
						)}
						style={{
							width: `${panelWidthPercent}%`,
							...(sizeState.maxHeight === undefined ? {} : { maxHeight: sizeState.maxHeight }),
						}}
						aria-hidden={index !== safeIndex}
						{...(index !== safeIndex ? { inert: true as const } : {})}
					>
						{panel}
					</div>
				))}
			</div>
		</div>
	);
}

type WiChatDialogHeaderProps = {
	title: ReactNode;
	subtitle?: ReactNode;
	titleId?: string;
	className?: string;
};

export function WiChatDialogHeader({
	title,
	subtitle,
	titleId,
	className,
}: WiChatDialogHeaderProps) {
	return (
		<header className={cn(authCardInsetXClass, "shrink-0 pb-4 text-center sm:pb-5", className)}>
			<div className="space-y-2">
				<h2 id={titleId} className={wichatDialogTitleClass}>
					{title}
				</h2>
				{subtitle ? <p className={wichatDialogSubtitleClass}>{subtitle}</p> : null}
			</div>
		</header>
	);
}

type WiChatDialogBodyProps = {
	children: ReactNode;
	className?: string;
	/** Apply horizontal auth-card inset padding (set `false` for full-bleed banners). */
	insetX?: boolean;
};

export function WiChatDialogBody({ children, className, insetX = true }: WiChatDialogBodyProps) {
	return (
		<div
			className={cn(
				insetX && authCardInsetXClass,
				"overlay-scroll min-h-0 flex-1 overflow-y-auto overscroll-contain",
				className,
			)}
		>
			{children}
		</div>
	);
}

type WiChatDialogFooterProps = {
	children: ReactNode;
	className?: string;
};

/** Sticky dialog footer — actions, secondary CTAs, etc. */
export function WiChatDialogFooter({ children, className }: WiChatDialogFooterProps) {
	return (
		<footer className={cn(authCardInsetXClass, "shrink-0 pt-4 pb-1 sm:pt-5", className)}>
			{children}
		</footer>
	);
}

/** Back + primary submit row (create / customize steps). */
export function WiChatDialogFooterActions({
	backLabel,
	onBack,
	primaryLabel,
	onPrimary,
	primaryType = "button",
	primaryDisabled,
	primaryForm,
	backClassName,
	primaryClassName,
}: {
	backLabel: ReactNode;
	onBack: () => void;
	primaryLabel: ReactNode;
	onPrimary?: () => void;
	primaryType?: "button" | "submit";
	primaryDisabled?: boolean;
	primaryForm?: string;
	backClassName?: string;
	primaryClassName?: string;
}) {
	return (
		<div className="flex items-center justify-between gap-3">
			<Button type="button" variant="ghost" className={backClassName} onClick={onBack}>
				{backLabel}
			</Button>
			<Button
				type={primaryType}
				form={primaryForm}
				className={primaryClassName}
				disabled={primaryDisabled}
				onClick={onPrimary}
			>
				{primaryLabel}
			</Button>
		</div>
	);
}
