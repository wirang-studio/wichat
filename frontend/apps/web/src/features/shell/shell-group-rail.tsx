"use client";

import { Tooltip as TooltipPrimitive } from "@base-ui/react/tooltip";
import { useQueryClient } from "@tanstack/react-query";
import { CircleHelp, Compass, Download, Plus } from "lucide-react";
import { usePathname, useRouter } from "next/navigation";
import { memo, useCallback, useState } from "react";
import { useChannelNavigation } from "@/features/channel/channel-navigation-provider";
import { useTranslation } from "react-i18next";
import { ICON_RAIL_WIDTH_PX } from "@/components/layout/shell-chrome-context";
import {
	shellRailAsideClass,
	shellRailAsideInnerClass,
	shellRailChromeState,
} from "@/components/layout/shell-rail/shell-rail-aside";
import {
	IconRailActionRow,
	IconRailWorkspaceRow,
} from "@/components/layout/shell-rail/icon-rail-row";
import { useGroupOnboarding } from "@/features/group/group-onboarding-provider";
import { GroupRailAddGroupContextMenu } from "@/features/shell/components/group-rail-add-group-context-menu";
import {
	createGroupRailTooltipHandle,
	GroupRailHoverTooltip,
	GroupRailTooltipTile,
} from "@/features/shell/components/group-rail-hover-card";
import { ShellGroupRailList } from "@/features/shell/components/shell-group-rail-list";
import { useMyGroupsQuery } from "@/hooks/use-my-groups-query";
import { APP_DISCOVERY_PATH, APP_DOWNLOADS_PATH } from "@/lib/app-routes";
import { readLastChannel } from "@/lib/last-channel-storage";
import { cn } from "@/lib/utils";
import * as channelQuery from "@/services/channel/channel.query";
import type { MyGroup } from "@/services/group/group.service";

export const SHELL_GROUP_RAIL_WIDTH_PX = ICON_RAIL_WIDTH_PX;

type ShellGroupRailProps = {
	open: boolean;
	activeGroupId?: string;
	activeChannelId?: string;
	onSelectGroup?: () => void;
	className?: string;
};

export const ShellGroupRail = memo(function ShellGroupRail({
	open,
	activeGroupId,
	activeChannelId,
	onSelectGroup,
	className,
}: ShellGroupRailProps) {
	const { t } = useTranslation();
	const router = useRouter();
	const pathname = usePathname();
	const queryClient = useQueryClient();
	const { navigateToChannel } = useChannelNavigation();
	const { openOnboarding } = useGroupOnboarding();
	const myGroups = useMyGroupsQuery();
	const groups = myGroups.data ?? [];
	const onDiscovery = !activeGroupId && pathname === APP_DISCOVERY_PATH;
	const [tooltipHandle] = useState(createGroupRailTooltipHandle);
	const [isDraggingGroup, setIsDraggingGroup] = useState(false);

	const resolveChannelId = useCallback(
		(groupId: string, defaultChannelId: string) => {
			const last = readLastChannel();
			if (last?.groupId === groupId) {
				return last.channelId;
			}
			if (activeGroupId === groupId && activeChannelId) {
				return activeChannelId;
			}
			return defaultChannelId;
		},
		[activeChannelId, activeGroupId],
	);

	const prefetchGroupChannels = useCallback(
		(groupId: string) => {
			void queryClient.prefetchQuery(channelQuery.groupChannelsQueryOpts(groupId));
		},
		[queryClient],
	);

	const navigateGroup = useCallback(
		(group: MyGroup) => {
			if (group.id === activeGroupId) {
				onSelectGroup?.();
				return;
			}
			const channelId = resolveChannelId(group.id, group.default_channel_id);
			void queryClient.prefetchQuery(channelQuery.groupChannelsQueryOpts(group.id));
			navigateToChannel(group.id, channelId);
			onSelectGroup?.();
		},
		[activeGroupId, navigateToChannel, onSelectGroup, queryClient, resolveChannelId],
	);

	return (
		<TooltipPrimitive.Provider delay={0} closeDelay={0}>
			<aside
				className={cn(shellRailAsideClass(), className)}
				data-state={shellRailChromeState(open)}
				aria-label={t("shell.group_rail_label")}
				aria-hidden={!open}
			>
				<div className="flex flex-col gap-3">
					<div className={shellRailAsideInnerClass()}>
						<ShellGroupRailList
							groups={groups}
							activeGroupId={activeGroupId}
							activeChannelId={activeChannelId}
							tooltipHandle={tooltipHandle}
							onDraggingChange={setIsDraggingGroup}
							onNavigate={navigateGroup}
							onPrefetchGroup={prefetchGroupChannels}
						/>
					</div>
					<div className={shellRailAsideInnerClass()}>
						<IconRailActionRow>
							<GroupRailAddGroupContextMenu
								onJoin={() => openOnboarding("join")}
								onCreate={() => openOnboarding("create")}
							>
								<GroupRailTooltipTile
									variant="muted"
									label={t("shell.add_group")}
									tooltipHandle={tooltipHandle}
									onClick={() => openOnboarding("pick")}
								>
									<Plus aria-hidden className="size-5 md:size-[18px]" strokeWidth={2} />
								</GroupRailTooltipTile>
							</GroupRailAddGroupContextMenu>
						</IconRailActionRow>
						<IconRailWorkspaceRow selected={onDiscovery}>
							<GroupRailTooltipTile
								variant={onDiscovery ? "primary" : "muted"}
								label={t("shell.discovery")}
								tooltipHandle={tooltipHandle}
								aria-current={onDiscovery ? "page" : undefined}
								onClick={() => {
									if (!onDiscovery) {
										router.push(APP_DISCOVERY_PATH);
									}
									onSelectGroup?.();
								}}
							>
								<Compass aria-hidden className="size-5 md:size-[18px]" strokeWidth={2} />
							</GroupRailTooltipTile>
						</IconRailWorkspaceRow>
						<IconRailActionRow>
							<GroupRailTooltipTile
								variant="muted"
								label={t("shell.download_apps")}
								tooltipHandle={tooltipHandle}
								onClick={() => window.open(APP_DOWNLOADS_PATH, "_blank", "noopener,noreferrer")}
							>
								<Download aria-hidden className="size-5 md:size-[18px]" strokeWidth={2} />
							</GroupRailTooltipTile>
						</IconRailActionRow>
					</div>
				</div>
				<div className={shellRailAsideInnerClass("md:hidden")}>
					<IconRailActionRow>
						<GroupRailTooltipTile
							variant="ghost"
							label="Help"
							tooltipHandle={tooltipHandle}
							onClick={() => {
								window.open(
									"https://www.linkedin.com/in/putra-rama-setiawan/",
									"_blank",
									"noopener,noreferrer",
								);
								onSelectGroup?.();
							}}
						>
							<CircleHelp aria-hidden className="size-5 md:size-[18px]" strokeWidth={2} />
						</GroupRailTooltipTile>
					</IconRailActionRow>
				</div>
			</aside>
			<GroupRailHoverTooltip handle={tooltipHandle} disabled={isDraggingGroup} />
		</TooltipPrimitive.Provider>
	);
});
