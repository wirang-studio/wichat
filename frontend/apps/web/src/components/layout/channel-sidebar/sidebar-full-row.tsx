"use client";

import type { ChannelLastMessage } from "@wichat/contracts/chat/channel";
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

function formatPreviewTime(iso: string): string {
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) {
		return "";
	}
	const now = new Date();
	const sameDay =
		d.getFullYear() === now.getFullYear() &&
		d.getMonth() === now.getMonth() &&
		d.getDate() === now.getDate();
	if (sameDay) {
		return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
	}
	return `${String(d.getDate()).padStart(2, "0")}/${String(d.getMonth() + 1).padStart(2, "0")}`;
}

export type SidebarFullRowProps = {
	icon: ReactNode;
	label: string;
	isDm?: boolean;
	lastMessage?: ChannelLastMessage | null;
	selfUserId?: string;
	selected?: boolean;
	unread?: boolean;
	onSelect: () => void;
	onPrefetch?: () => void;
	onPrefetchIntent?: () => void;
	menuId?: string;
	activeMenuId?: string | null;
	onActiveMenuIdChange?: (id: string | null) => void;
};

/** Full (2-line) sidebar row for channels & DMs with avatar/icon, timestamp, and last message preview. */
export function SidebarFullRow({
	icon,
	label,
	isDm = false,
	lastMessage,
	selfUserId,
	selected = false,
	unread = false,
	onSelect,
	onPrefetch,
	onPrefetchIntent,
}: SidebarFullRowProps) {
	const isMine = Boolean(
		lastMessage?.sender_id && selfUserId && lastMessage.sender_id === selfUserId,
	);
	const timeLabel = lastMessage?.created_at ? formatPreviewTime(lastMessage.created_at) : "";
	const previewText = lastMessage?.body_preview?.trim() ?? "";

	return (
		<li data-selected={selected ? "true" : undefined} className="group/row relative list-none">
			<button
				type="button"
				onClick={onSelect}
				onMouseEnter={onPrefetch}
				onFocus={onPrefetchIntent}
				className={cn(
					"flex w-full items-center gap-3 rounded-lg px-2 py-2.5 text-left transition-colors hover:bg-sidebar-accent md:py-2",
					selected && "bg-sidebar-accent",
				)}
			>
				<div className="shrink-0">
					{isDm ? (
						icon
					) : (
						<div className="flex size-11 items-center justify-center rounded-full bg-muted/80 md:size-9 [&>*]:!size-11 md:[&>*]:!size-9 [&>*]:!rounded-full">
							{icon}
						</div>
					)}
				</div>

				<div className="min-w-0 flex-1 space-y-0.5">
					<div className="flex items-center justify-between gap-2">
						<span
							className={cn(
								"min-w-0 truncate text-base leading-tight text-sidebar-foreground md:text-[13.5px]",
								selected || unread ? "font-semibold" : "font-medium",
							)}
						>
							{label}
						</span>
						{timeLabel ? (
							<span className="shrink-0 text-xs tabular-nums text-muted-foreground md:text-[11px]">
								{timeLabel}
							</span>
						) : null}
					</div>

					<p className="truncate text-sm leading-snug text-muted-foreground md:text-xs">
						{lastMessage ? (
							<>
								{isMine ? <span className="font-medium text-foreground/90">You: </span> : null}
								<span>{previewText || "Attachment"}</span>
							</>
						) : (
							<span className="opacity-65">No messages yet</span>
						)}
					</p>
				</div>
			</button>
		</li>
	);
}
