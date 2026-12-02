"use client";

import { Tooltip as TooltipPrimitive } from "@base-ui/react/tooltip";
import { MonitorUp, Volume2 } from "lucide-react";
import { memo, type ComponentProps } from "react";
import { IconRailTileButton } from "@/components/layout/shell-rail/icon-rail-tile-button";
import type {
	GroupRailVoiceSummary,
	RailVoiceParticipant,
} from "@/features/shell/lib/group-rail-voice-summary";
import { floatingPositionerDefaults } from "@/lib/floating-position";
import { menuDropdownTriggerLabelClass } from "@/lib/menu-chrome";
import { userInitials } from "@/lib/user-initials";
import { cn } from "@/lib/utils";

const MAX_VISIBLE_AVATARS = 5;
const floating = floatingPositionerDefaults();

export type GroupRailHoverPayload = {
	groupName: string;
	voiceSummary?: GroupRailVoiceSummary | null;
};

export function createGroupRailTooltipHandle() {
	return TooltipPrimitive.createHandle<GroupRailHoverPayload>();
}

type ParticipantAvatarStackProps = {
	participants: readonly RailVoiceParticipant[];
	maxVisible?: number;
};

function ParticipantAvatarStack({
	participants,
	maxVisible = MAX_VISIBLE_AVATARS,
}: ParticipantAvatarStackProps) {
	const visible = participants.slice(0, maxVisible);
	const overflow = participants.length - visible.length;

	return (
		<div className="flex items-center">
			<div className="flex items-center -space-x-1.5">
				{visible.map((person) => (
					<span
						key={person.id}
						className="relative inline-flex size-6 shrink-0 items-center justify-center overflow-hidden rounded-full bg-muted text-[10px] font-semibold text-muted-foreground ring-[1.5px] ring-popover"
					>
						{person.avatarUrl ? (
							/* eslint-disable-next-line @next/next/no-img-element -- Small local/object avatar inside single shared Tooltip Portal. */
							<img
								src={person.avatarUrl}
								alt={person.name}
								width={24}
								height={24}
								loading="eager"
								decoding="async"
								className="size-full object-cover"
							/>
						) : (
							<span>{userInitials(person.name)}</span>
						)}
					</span>
				))}
			</div>
			{overflow > 0 ? (
				<span className="ml-0.5 inline-flex h-6 min-w-6 shrink-0 items-center justify-center rounded-full bg-muted px-1.5 text-[11px] font-semibold tabular-nums text-foreground">
					+{overflow}
				</span>
			) : null}
		</div>
	);
}

export const GroupRailHoverCardContent = memo(function GroupRailHoverCardContent({
	groupName,
	voiceSummary,
}: GroupRailHoverPayload) {
	const voiceParticipants = voiceSummary?.voiceParticipants ?? [];
	const screenSharers = voiceSummary?.screenSharers ?? [];
	const hasVoice = voiceParticipants.length > 0;
	const hasScreenShare = hasVoice && screenSharers.length > 0;

	return (
		<div className="w-max max-w-[15rem]">
			<div className={cn(menuDropdownTriggerLabelClass, "max-w-full text-popover-foreground")}>
				{groupName}
			</div>

			{hasVoice ? (
				<div className="mt-2.5 flex items-center gap-2.5">
					<span
						className="flex w-4 shrink-0 items-center justify-center text-muted-foreground"
						aria-hidden
					>
						<Volume2 className="size-4" strokeWidth={2} />
					</span>
					<ParticipantAvatarStack participants={voiceParticipants} />
				</div>
			) : null}

			{hasScreenShare ? (
				<div className="mt-2 flex items-center gap-2.5">
					<span
						className="flex w-4 shrink-0 items-center justify-center text-muted-foreground"
						aria-hidden
					>
						<MonitorUp className="size-4" strokeWidth={2} />
					</span>
					<ParticipantAvatarStack participants={screenSharers} />
				</div>
			) : null}
		</div>
	);
});

type GroupRailHoverTooltipProps = {
	handle: ReturnType<typeof createGroupRailTooltipHandle>;
	disabled?: boolean;
};

/** Single shared Portal + Positioner + Popup for all rail tiles (instant open/switch, zero remount). */
export function GroupRailHoverTooltip({ handle, disabled = false }: GroupRailHoverTooltipProps) {
	return (
		<TooltipPrimitive.Root handle={handle} disableHoverablePopup disabled={disabled}>
			{({ payload }) => (
				<TooltipPrimitive.Portal>
					<TooltipPrimitive.Positioner
						{...floating}
						side="right"
						sideOffset={10}
						className="z-[100] pointer-events-none outline-none transition-[top,left,transform] duration-100 ease-out data-[instant]:transition-none motion-reduce:transition-none"
					>
						{payload ? (
							<TooltipPrimitive.Popup
								className={cn(
									"pointer-events-none rounded-xl border border-border bg-popover text-popover-foreground shadow-elevated outline-none",
									payload.voiceSummary?.voiceParticipants.length ? "px-3.5 py-2.5" : "px-3 py-2",
									"transform-gpu will-change-[transform,opacity] origin-[var(--transform-origin)]",
									"transition-[transform,opacity] duration-100 ease-out data-[starting-style]:-translate-x-1 data-[starting-style]:scale-[0.97] data-[starting-style]:opacity-0 data-[ending-style]:duration-75 data-[ending-style]:opacity-0 motion-reduce:transition-none",
								)}
							>
								<GroupRailHoverCardContent
									groupName={payload.groupName}
									voiceSummary={payload.voiceSummary}
								/>
							</TooltipPrimitive.Popup>
						) : null}
					</TooltipPrimitive.Positioner>
				</TooltipPrimitive.Portal>
			)}
		</TooltipPrimitive.Root>
	);
}

type GroupRailTooltipTileProps = Omit<ComponentProps<typeof IconRailTileButton>, "aria-label"> & {
	label: string;
	tooltipHandle: ReturnType<typeof createGroupRailTooltipHandle>;
	voiceSummary?: GroupRailVoiceSummary | null;
};

/** Shared zero-delay rail button wired to the rail's single `GroupRailHoverTooltip` handle. */
export function GroupRailTooltipTile({
	label,
	tooltipHandle,
	voiceSummary,
	children,
	onPointerDown,
	onClick,
	...buttonProps
}: GroupRailTooltipTileProps) {
	return (
		<TooltipPrimitive.Trigger
			handle={tooltipHandle}
			payload={{ groupName: label, voiceSummary }}
			delay={0}
			closeDelay={0}
			render={
				<IconRailTileButton
					aria-label={label}
					{...buttonProps}
					onPointerDown={(event) => {
						tooltipHandle.close();
						onPointerDown?.(event);
					}}
					onClick={(event) => {
						tooltipHandle.close();
						onClick?.(event);
					}}
				>
					{children}
				</IconRailTileButton>
			}
		/>
	);
}
