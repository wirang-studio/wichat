"use client";

import { ChevronsDown } from "lucide-react";
import { useTranslation } from "react-i18next";

type JumpToLatestButtonProps = {
	unreadNewCount: number;
	onClick: () => void;
};

/**
 * Adaptive jump-to-latest control:
 * - Mobile & tablet (< lg): bottom-right circular `ChevronsDown` FAB with floating unread badge.
 * - Desktop (lg+): bottom-center frosted pill with `ChevronsDown` + localized label.
 */
export function JumpToLatestButton({ unreadNewCount, onClick }: JumpToLatestButtonProps) {
	const { t } = useTranslation();
	const hasUnread = unreadNewCount > 0;
	const label = hasUnread
		? t("chat.unread_new_messages", { count: unreadNewCount })
		: t("chat.jump_to_latest");
	const badgeText = unreadNewCount > 99 ? "99+" : String(unreadNewCount);

	return (
		<div className="pointer-events-none absolute inset-x-0 bottom-3 z-10 pr-[var(--scrollbar-gutter-offset)] animate-in fade-in slide-in-from-bottom-2 duration-150 md:bottom-3.5 lg:inset-x-auto lg:bottom-4 lg:left-1/2 lg:-translate-x-1/2 lg:pr-0">
			<div className="mx-auto flex w-full max-w-4xl justify-end px-2 sm:px-4 md:px-5 lg:w-auto lg:max-w-none lg:px-0">
				<div className="flex w-[46px] justify-center md:w-12 lg:w-auto">
					<button
						type="button"
						onClick={onClick}
						aria-label={label}
						className="pointer-events-auto relative flex size-8 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-sm transition-[transform,filter] duration-150 hover:brightness-110 active:scale-95 md:size-9 lg:h-7 lg:w-auto lg:gap-1.5 lg:px-3 lg:py-1"
					>
						{hasUnread ? (
							<span className="absolute -top-1.5 left-1/2 flex h-4 min-w-4 -translate-x-1/2 items-center justify-center rounded-full bg-emerald-500 px-1 text-[10px] font-semibold text-white tabular-nums ring-2 ring-chat-surface shadow-xs lg:hidden">
								{badgeText}
							</span>
						) : null}

						{hasUnread ? (
							<span
								aria-hidden="true"
								className="hidden size-1.5 shrink-0 rounded-full bg-emerald-400 lg:inline-block"
							/>
						) : null}

						<ChevronsDown
							className="size-[18px] shrink-0 md:size-5 lg:size-4"
							strokeWidth={2.1}
							aria-hidden="true"
						/>

						<span className="hidden text-[11px] font-medium whitespace-nowrap lg:inline">
							{label}
						</span>
					</button>
				</div>
			</div>
		</div>
	);
}
