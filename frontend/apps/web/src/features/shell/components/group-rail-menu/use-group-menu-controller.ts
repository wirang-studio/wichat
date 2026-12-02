"use client";

import type { Group } from "@wichat/contracts/group";
import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useCallback, useState } from "react";
import { useTranslation } from "react-i18next";
import { toast } from "sonner";
import { isGroupMember } from "@/features/shell/lib/group-permissions";
import { hasAnyGroupPermission, hasGroupPermission } from "@/lib/group-permissions";
import { translateError } from "@/integrations/i18n/translate-error";
import { APP_DISCOVERY_PATH } from "@/lib/app-routes";
import { clearLastChannelIfGroup } from "@/lib/last-channel-storage";
import { useLeaveGroupMutation } from "@/services/group/group.mutation";
import { myGroupsQueryOpts } from "@/services/group/group.query";

type UseGroupMenuControllerParams = {
	group: Group;
	activeGroupId?: string;
};

export function useGroupMenuController({ group, activeGroupId }: UseGroupMenuControllerParams) {
	const { t } = useTranslation();
	const router = useRouter();
	const queryClient = useQueryClient();
	const leaveGroup = useLeaveGroupMutation();
	const [leaveDialogOpen, setLeaveDialogOpen] = useState(false);
	const [hideMutedChannels, setHideMutedChannels] = useState(false);
	const [showAllChannels, setShowAllChannels] = useState(false);

	const canInvite = hasGroupPermission(group, "create_invite");
	const canOpenSettings =
		group.role === "owner" ||
		hasAnyGroupPermission(group, ["manage_group", "manage_roles", "kick_members", "ban_members"]);
	const canManageChannels = hasGroupPermission(group, "manage_channels");
	const manage = canOpenSettings || canManageChannels;
	const showMemberLeave = isGroupMember(group.role);

	const resetMenuState = useCallback(() => {
		setHideMutedChannels(false);
		setShowAllChannels(false);
	}, []);

	const openLeaveDialog = useCallback(() => {
		setLeaveDialogOpen(true);
	}, []);

	const showComingSoon = useCallback(() => {
		toast.message(t("shell.group_rail_menu.coming_soon"));
	}, [t]);

	const afterRemovedFromGroup = useCallback(async () => {
		clearLastChannelIfGroup(group.id);
		await queryClient.fetchQuery(myGroupsQueryOpts());
		if (activeGroupId === group.id) {
			router.push(APP_DISCOVERY_PATH);
		}
	}, [activeGroupId, group.id, queryClient, router]);

	const confirmLeave = useCallback(() => {
		leaveGroup.mutate(group.id, {
			onSuccess: () => {
				setLeaveDialogOpen(false);
				void afterRemovedFromGroup();
			},
			onError: (error) => {
				toast.error(translateError(t, error));
			},
		});
	}, [afterRemovedFromGroup, group.id, leaveGroup, t]);

	const copyGroupId = useCallback(
		async (closeMenu: () => void) => {
			try {
				await navigator.clipboard.writeText(group.id);
				toast.success(t("shell.group_rail_menu.copy_id_success"));
				closeMenu();
			} catch {
				toast.error(t("shell.group_rail_menu.coming_soon"));
			}
		},
		[group.id, t],
	);

	return {
		group,
		manage,
		canInvite,
		canOpenSettings,
		canManageChannels,
		showMemberLeave,
		leaveDialogOpen,
		setLeaveDialogOpen,
		openLeaveDialog,
		confirmLeave,
		hideMutedChannels,
		setHideMutedChannels,
		showAllChannels,
		setShowAllChannels,
		resetMenuState,
		showComingSoon,
		copyGroupId,
		leavePending: leaveGroup.isPending,
	};
}
