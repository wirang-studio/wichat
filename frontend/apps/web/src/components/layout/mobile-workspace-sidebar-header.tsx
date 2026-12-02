"use client";

import { Menu } from "@base-ui/react/menu";
import type { Group } from "@wichat/contracts/group";
import { Menu as MenuIcon, MessageSquarePlus, PanelLeft } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { useShellRailOpen, useShellRailToggle } from "@/components/layout/shell-chrome-context";
import { ShellSearchInput } from "@/components/layout/shell-search-input";
import {
	WorkspaceHeaderIconButton,
	workspaceHeaderIconClass,
} from "@/components/layout/workspace-header-icon-button";
import { WiChatMenuPositioner } from "@/components/ui/menu-positioner";
import { GroupHeaderDropdownContent } from "@/features/shell/components/group-rail-menu/group-header-dropdown-content";
import {
	GroupMenuKitProvider,
	dropdownMenuKit,
} from "@/features/shell/components/group-rail-menu/group-menu-kit";
import { LeaveGroupConfirmDialog } from "@/features/shell/components/group-rail-menu/leave-group-confirm-dialog";
import { useGroupMenuController } from "@/features/shell/components/group-rail-menu/use-group-menu-controller";
import { useMyGroupsQuery } from "@/hooks/use-my-groups-query";
import { menuPopupClass, menuPositionerClass } from "@/lib/menu-chrome";
import { cn } from "@/lib/utils";

function MobileGroupMenuButton({ group, activeGroupId }: { group: Group; activeGroupId?: string }) {
	const { t } = useTranslation();
	const [dropdownOpen, setDropdownOpen] = useState(false);
	const controller = useGroupMenuController({ group, activeGroupId });

	return (
		<>
			<Menu.Root
				open={dropdownOpen}
				onOpenChange={(open) => {
					setDropdownOpen(open);
					if (!open) controller.resetMenuState();
				}}
			>
				<Menu.Trigger
					render={
						<WorkspaceHeaderIconButton
							aria-label={t("shell.group_header_menu.label", { name: group.name })}
						>
							<MenuIcon className={workspaceHeaderIconClass} strokeWidth={2} />
						</WorkspaceHeaderIconButton>
					}
				/>
				<Menu.Portal>
					<WiChatMenuPositioner
						className={menuPositionerClass}
						side="bottom"
						align="end"
						sideOffset={6}
					>
						<Menu.Popup className={menuPopupClass}>
							<GroupMenuKitProvider kit={dropdownMenuKit}>
								<GroupHeaderDropdownContent
									group={group}
									closeMenu={() => setDropdownOpen(false)}
									controller={controller}
								/>
							</GroupMenuKitProvider>
						</Menu.Popup>
					</WiChatMenuPositioner>
				</Menu.Portal>
			</Menu.Root>

			<LeaveGroupConfirmDialog
				group={group}
				open={controller.leaveDialogOpen}
				onOpenChange={controller.setLeaveDialogOpen}
				onConfirm={controller.confirmLeave}
				confirmDisabled={controller.leavePending}
			/>
		</>
	);
}

type MobileWorkspaceSidebarHeaderProps = {
	groupId?: string;
	className?: string;
};

/** Mobile (< md) Sidebar Chat header: rail toggle + group title + search, new message, and group menu. */
export function MobileWorkspaceSidebarHeader({
	groupId,
	className,
}: MobileWorkspaceSidebarHeaderProps) {
	const { t } = useTranslation();
	const railOpen = useShellRailOpen();
	const toggleRail = useShellRailToggle();
	const myGroups = useMyGroupsQuery();
	const activeGroup = groupId ? myGroups.data?.find((g) => g.id === groupId) : undefined;

	return (
		<header
			className={cn(
				"flex h-[calc(56px+env(safe-area-inset-top))] min-h-[56px] w-full shrink-0 items-center justify-between gap-2 bg-sidebar px-3.5 pt-[env(safe-area-inset-top)] text-sidebar-foreground",
				className,
			)}
		>
			<div className="flex min-w-0 items-center gap-2">
				{toggleRail ? (
					<WorkspaceHeaderIconButton
						aria-label={railOpen ? t("shell.hide_rail") : t("shell.show_rail")}
						aria-pressed={railOpen}
						aria-expanded={railOpen}
						onClick={toggleRail}
					>
						<PanelLeft className={workspaceHeaderIconClass} strokeWidth={2} />
					</WorkspaceHeaderIconButton>
				) : null}
				{activeGroup?.name ? (
					<span className="truncate select-none text-[17px] font-bold tracking-tight text-sidebar-foreground">
						{activeGroup.name}
					</span>
				) : null}
			</div>

			<div className="flex shrink-0 items-center gap-1">
				<ShellSearchInput variant="icon" />
				{activeGroup ? (
					<>
						<WorkspaceHeaderIconButton aria-label="New message">
							<MessageSquarePlus className={workspaceHeaderIconClass} strokeWidth={2} />
						</WorkspaceHeaderIconButton>
						<MobileGroupMenuButton group={activeGroup} activeGroupId={groupId} />
					</>
				) : null}
			</div>
		</header>
	);
}
