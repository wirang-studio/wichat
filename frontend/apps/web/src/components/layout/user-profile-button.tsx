"use client";

import type { ButtonHTMLAttributes } from "react";
import { UserAvatar } from "@/components/ui/user-avatar";
import type { UserPresenceStatus } from "@/lib/user-status";
import { cn } from "@/lib/utils";

type UserProfileButtonProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, "children"> & {
	displayName: string;
	secondaryText: string;
	avatarUrl: string;
	initials: string;
	status?: UserPresenceStatus | "offline";
	statusRingClassName?: string;
};

export function UserProfileButton({
	displayName,
	secondaryText,
	avatarUrl,
	initials,
	status,
	statusRingClassName = "ring-chat-surface",
	className,
	type = "button",
	...props
}: UserProfileButtonProps) {
	return (
		<button
			type={type}
			className={cn(
				"flex min-h-9 min-w-0 flex-1 items-center gap-3 rounded-lg py-0.5 text-left transition-colors md:gap-2 md:px-1.5 md:py-1 md:hover:bg-sidebar-accent",
				className,
			)}
			{...props}
		>
			<span className="-my-2 -ml-[36px] shrink-0 md:hidden">
				<UserAvatar
					src={avatarUrl}
					initials={initials}
					size="lg"
					dotPx={14}
					status={status}
					statusRingClassName={statusRingClassName}
					className="size-[58px] rounded-full ring-[3px] ring-background"
				/>
			</span>
			<span className="hidden shrink-0 md:inline-flex">
				<UserAvatar
					src={avatarUrl}
					initials={initials}
					size="sm"
					status={status}
					statusRingClassName={statusRingClassName}
				/>
			</span>
			<div className="flex min-w-0 flex-1 flex-col gap-0.5">
				<p className="truncate text-[17px] font-semibold leading-tight text-foreground md:text-[13px]">
					{displayName}
				</p>
				<p
					className="truncate text-[13.5px] leading-tight text-muted-foreground md:text-[11px]"
					suppressHydrationWarning
				>
					{secondaryText}
				</p>
			</div>
		</button>
	);
}
