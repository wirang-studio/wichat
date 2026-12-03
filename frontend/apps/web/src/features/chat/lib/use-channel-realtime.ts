"use client";

import { useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { useEffect } from "react";
import { isPublicEntityId } from "@wichat/contracts/common";
import type { ChannelsList } from "@wichat/contracts/chat/channel";
import type { MessagesList } from "@wichat/contracts/chat/message";
import {
	applyMessageToInfinite,
	type ChannelMessagesInfiniteData,
	GAP_FILL_BURST_MESSAGES,
	highestSeqInInfinite,
	mergeGapFillIntoInfinite,
} from "@/features/chat/lib/message-sync";
import {
	removeInfiniteChannelMessage,
	updateInfiniteChannelMessageReactions,
} from "@/features/chat/lib/channel-message";
import { channelSeqValue } from "@/features/chat/lib/message-seq";
import { subscribeChatChannel } from "@/integrations/realtime/chat-channel";
import { sessionQueryOpts } from "@/services/auth/auth.query";
import { groupChannelsQueryOpts } from "@/services/channel/channel.query";
import { Q_CHANNEL_MESSAGES, Q_PINNED_MESSAGES } from "@/services/message/message.key";
import { GAP_FILL_PAGE_SIZE } from "@/features/chat/lib/message-sync";
import { listChannelMessages } from "@/services/message/message.service";

async function replayGapAfterSeq(
	groupId: string,
	channelId: string,
	afterSeq: number,
): Promise<MessagesList> {
	const merged: MessagesList = { messages: [] };
	let cursor = afterSeq;
	let fetched = 0;

	while (fetched < GAP_FILL_BURST_MESSAGES) {
		const page = await listChannelMessages(groupId, channelId, {
			limit: GAP_FILL_PAGE_SIZE,
			afterChannelSeq: cursor > 0 ? cursor : undefined,
		});
		if (!page.messages.length) {
			break;
		}
		merged.messages.push(...page.messages);
		fetched += page.messages.length;
		const last = page.messages[page.messages.length - 1];
		const lastSeq = channelSeqValue(last.channel_seq);
		if (lastSeq <= cursor) {
			break;
		}
		cursor = lastSeq;
		if (!page.has_more) {
			break;
		}
	}

	return merged;
}

export function useChannelRealtime(
	groupId: string,
	channelId: string,
	onMessageReceived?: (authorId: string) => void,
	onTypingStarted?: (userId: string) => void,
) {
	const queryClient = useQueryClient();
	const { data: sessionUser } = useQuery(sessionQueryOpts());

	useEffect(() => {
		if (!isPublicEntityId(groupId) || !isPublicEntityId(channelId)) {
			return;
		}

		const queryKey = [Q_CHANNEL_MESSAGES, groupId, channelId];

		return subscribeChatChannel({
			groupId,
			channelId,
			onMessageCreated: (message) => {
				queryClient.setQueryData<InfiniteData<MessagesList>>(queryKey, (prev) =>
					applyMessageToInfinite(prev, message, sessionUser?.id),
				);
				queryClient.setQueryData<ChannelsList>(groupChannelsQueryOpts(groupId).queryKey, (prev) => {
					if (!prev) return prev;
					return {
						...prev,
						channels: prev.channels.map((ch) =>
							ch.id === channelId
								? {
										...ch,
										last_message: {
											id: message.id,
											sender_id: message.author_id,
											body_preview: message.body.slice(0, 160),
											created_at: message.created_at,
										},
									}
								: ch,
						),
					};
				});
				onMessageReceived?.(message.author_id);
			},
			onMessageUpdated: (message) => {
				queryClient.setQueryData<InfiniteData<MessagesList>>(queryKey, (prev) =>
					applyMessageToInfinite(prev, message, sessionUser?.id),
				);
				void queryClient.invalidateQueries({
					queryKey: [Q_PINNED_MESSAGES, groupId, channelId],
				});
			},
			onMessageDeleted: (messageId) => {
				queryClient.setQueryData<InfiniteData<MessagesList>>(queryKey, (prev) =>
					removeInfiniteChannelMessage(prev, messageId),
				);
				void queryClient.invalidateQueries({
					queryKey: [Q_PINNED_MESSAGES, groupId, channelId],
				});
			},
			onMessageReactionsUpdated: (messageId, reactions) => {
				queryClient.setQueryData<InfiniteData<MessagesList>>(queryKey, (prev) =>
					updateInfiniteChannelMessageReactions(prev, messageId, reactions),
				);
			},
			onTypingStarted,
			onReconnect: () => {
				void queryClient.invalidateQueries({
					queryKey: [Q_CHANNEL_MESSAGES],
					predicate: (query) =>
						query.queryKey[0] === Q_CHANNEL_MESSAGES &&
						(query.queryKey[1] !== groupId || query.queryKey[2] !== channelId),
					refetchType: "none",
				});
				const prev = queryClient.getQueryData<ChannelMessagesInfiniteData>(queryKey);
				if (prev?.meta?.newestTrimmed) {
					return;
				}
				const afterSeq = highestSeqInInfinite(prev);
				if (afterSeq === 0) {
					void queryClient.invalidateQueries({ queryKey });
					return;
				}
				void replayGapAfterSeq(groupId, channelId, afterSeq)
					.then((gapPage) => {
						if (!gapPage.messages.length) {
							return;
						}
						queryClient.setQueryData<InfiniteData<MessagesList>>(queryKey, (current) =>
							mergeGapFillIntoInfinite(current, gapPage, sessionUser?.id),
						);
					})
					.catch(() => {
						// keep cache until manual refresh
					});
			},
			onSubscribeDenied: () => {
				void queryClient.invalidateQueries({
					queryKey: groupChannelsQueryOpts(groupId).queryKey,
				});
			},
		});
	}, [groupId, channelId, queryClient, sessionUser?.id, onMessageReceived, onTypingStarted]);
}
