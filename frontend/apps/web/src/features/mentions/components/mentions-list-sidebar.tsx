"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft } from "lucide-react";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { useShellChrome } from "@/components/layout/shell-chrome-context";
import { MentionsFilterBar } from "@/features/mentions/components/mentions-filter-bar";
import { MentionsListRow } from "@/features/mentions/components/mentions-list-row";
import {
	mentionsFilterToKind,
	type MentionsFilterId,
} from "@/features/mentions/lib/mentions-filters";
import { sessionQueryOpts } from "@/services/auth/auth.query";
import type { GroupMentionHit } from "@wichat/contracts/chat/mentions";
import { groupChannelsQueryOpts } from "@/services/channel/channel.query";
import { groupMembersQueryOpts } from "@/services/invite/invite.query";
import {
	Q_GROUP_MENTIONS,
	Q_GROUP_MENTIONS_UNREAD,
	groupMentionsQueryOpts,
} from "@/services/mentions/mentions.query";
import { markGroupMentionsRead } from "@/services/mentions/mentions.service";

function formatMentionDate(iso: string): string {
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) {
		return "";
	}
	const day = String(d.getDate()).padStart(2, "0");
	const month = String(d.getMonth() + 1).padStart(2, "0");
	return `${day}/${month}`;
}

type MentionsListSidebarProps = {
	groupId: string;
	filter: MentionsFilterId;
	selectedChannelId?: string;
	selectedMessageId?: string;
	onSelect: (channelId: string, messageId: string) => void;
	onFilterChange: (filter: MentionsFilterId) => void;
	onBack?: () => void;
};

export function MentionsListSidebar({
	groupId,
	filter,
	selectedChannelId,
	selectedMessageId,
	onSelect,
	onFilterChange,
	onBack,
}: MentionsListSidebarProps) {
	const { t } = useTranslation();
	const { setMobilePane } = useShellChrome();
	const handleBack = onBack ?? (() => setMobilePane("sidebar"));
	const queryClient = useQueryClient();
	const markRead = useMutation({
		mutationFn: (messageIds: string[]) =>
			markGroupMentionsRead(groupId, { message_ids: messageIds }),
		onSuccess: async () => {
			await Promise.all([
				queryClient.invalidateQueries({ queryKey: [Q_GROUP_MENTIONS, groupId] }),
				queryClient.invalidateQueries({ queryKey: [Q_GROUP_MENTIONS_UNREAD, groupId] }),
			]);
		},
	});
	const kind = mentionsFilterToKind(filter);
	const listKind =
		kind === "unread" ? "unread" : kind === "channels" || kind === "chats" ? kind : undefined;
	const { data: sessionUser } = useQuery(sessionQueryOpts());
	const { data: channelsData } = useQuery(groupChannelsQueryOpts(groupId));
	const { data: membersData } = useQuery(groupMembersQueryOpts(groupId, ""));
	const { data, isPending, isError } = useQuery(
		groupMentionsQueryOpts(groupId, { kind: listKind, limit: 30 }),
	);

	const channelImageById = useMemo(() => {
		const map = new Map<string, string>();
		for (const ch of channelsData?.channels ?? []) {
			if (ch.id && ch.image_url) {
				map.set(ch.id, ch.image_url);
			}
		}
		return map;
	}, [channelsData?.channels]);

	const memberAvatarByName = useMemo(() => {
		const map = new Map<string, string>();
		for (const m of membersData?.members ?? []) {
			if (m.avatar_url) {
				if (m.display_name) {
					map.set(m.display_name.toLowerCase(), m.avatar_url);
				}
				if (m.username) {
					map.set(m.username.toLowerCase(), m.avatar_url);
				}
			}
		}
		return map;
	}, [membersData?.members]);

	const hits = data?.hits ?? [];

	return (
		<div className="flex h-full min-h-0 w-full flex-col border-r border-border bg-sidebar">
			<header className="flex h-[calc(52px+env(safe-area-inset-top))] min-h-[52px] w-full shrink-0 items-center gap-1.5 bg-sidebar px-3 pt-[env(safe-area-inset-top)] text-sidebar-foreground md:h-[46px] md:min-h-[46px] md:border-b md:border-black md:px-4 md:pt-0">
				<button
					type="button"
					onClick={handleBack}
					aria-label={t("dialog.back", "Back")}
					className="-ml-1.5 flex size-9 shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-foreground md:hidden"
				>
					<ArrowLeft className="size-5" strokeWidth={1.8} aria-hidden />
				</button>
				<h1 className="min-w-0 flex-1 truncate select-none text-[16px] font-bold tracking-tight text-sidebar-foreground md:text-[15px]">
					{t("shell.sidebar.mentions")}
				</h1>
			</header>
			<MentionsFilterBar filter={filter} onFilterChange={onFilterChange} />
			<div className="overlay-scroll min-h-0 flex-1 space-y-0.5 overflow-y-auto p-1.5">
				{isPending ? (
					<p className="px-3 py-6 text-center text-xs text-muted-foreground">
						{t("shell.loading")}
					</p>
				) : isError ? (
					<p className="px-3 py-6 text-center text-xs text-muted-foreground">
						{t("shell.mentions.load_error")}
					</p>
				) : hits.length === 0 ? (
					<p className="px-3 py-6 text-center text-xs text-muted-foreground">
						{t("shell.mentions.empty")}
					</p>
				) : (
					hits.map((hit: GroupMentionHit) => (
						<MentionsListRow
							key={`${hit.channel_id}-${hit.message_id}`}
							groupId={groupId}
							channelName={hit.channel_name}
							channelType={hit.channel_type}
							channelImageUrl={channelImageById.get(hit.channel_id)}
							authorDisplayName={hit.author_display_name}
							authorAvatarUrl={memberAvatarByName.get(hit.author_display_name.toLowerCase())}
							bodyPreview={hit.body_preview}
							createdAtLabel={formatMentionDate(hit.created_at)}
							isUnread={hit.is_unread}
							selected={
								selectedChannelId === hit.channel_id && selectedMessageId === hit.message_id
							}
							selfUserId={sessionUser?.id}
							onClick={() => {
								if (hit.is_unread) {
									markRead.mutate([hit.message_id]);
								}
								onSelect(hit.channel_id, hit.message_id);
							}}
						/>
					))
				)}
			</div>
		</div>
	);
}
