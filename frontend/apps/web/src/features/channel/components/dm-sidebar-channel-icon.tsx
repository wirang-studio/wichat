"use client";

import type { Channel } from "@wichat/contracts/chat/channel";
import type { GroupMember } from "@wichat/contracts/group/member";
import { ChannelListIcon } from "@/components/layout/channel-list-icon";
import { UserAvatar, type UserAvatarSize } from "@/components/ui/user-avatar";
import { memberPresenceDot } from "@/features/presence/presence-dot";
import { userInitials } from "@/lib/user-initials";

type DmSidebarChannelIconProps = {
	channel: Channel;
	peer?: GroupMember;
	size?: UserAvatarSize;
	className?: string;
};

export function DmSidebarChannelIcon({
	channel,
	peer,
	size = "xs",
	className,
}: DmSidebarChannelIconProps) {
	if (!peer) {
		return (
			<ChannelListIcon
				type={channel.type}
				channelName={channel.name}
				imageUrl={channel.image_url}
			/>
		);
	}

	return (
		<UserAvatar
			size={size}
			className={className}
			src={peer.avatar_url}
			initials={userInitials(peer.display_name, peer.username)}
			status={memberPresenceDot(peer)}
			statusRingClassName="ring-sidebar"
			alt=""
		/>
	);
}
