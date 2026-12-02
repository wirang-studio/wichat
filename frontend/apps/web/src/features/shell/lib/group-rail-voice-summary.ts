export type RailVoiceParticipant = {
	id: string;
	name: string;
	avatarUrl?: string | null;
};

export type GroupRailVoiceSummary = {
	channelName: string;
	voiceParticipants: readonly RailVoiceParticipant[];
	screenSharers: readonly RailVoiceParticipant[];
};

const PLACEHOLDER_VOICE_SUMMARY: GroupRailVoiceSummary = {
	channelName: "Lounge",
	voiceParticipants: [
		{ id: "demo-andrew", name: "Andrew", avatarUrl: "/avatars/demo/andrew.jpg" },
		{ id: "demo-diana", name: "Diana", avatarUrl: "/avatars/demo/diana.jpg" },
		{ id: "demo-daniel", name: "Daniel", avatarUrl: "/avatars/demo/daniel.jpg" },
		{ id: "demo-emily", name: "Emily", avatarUrl: "/avatars/demo/emily.jpg" },
		{ id: "demo-sophia", name: "Sophia", avatarUrl: "/avatars/demo/sophia.jpg" },
		{ id: "demo-marvell", name: "Marvell", avatarUrl: "/avatars/demo/marvell.png" },
		{ id: "demo-koh-yadi", name: "Koh Yadi", avatarUrl: "/avatars/demo/koh-yadi.jpg" },
	],
	screenSharers: [
		{ id: "demo-william", name: "William", avatarUrl: "/avatars/demo/william.jpg" },
		{ id: "demo-you", name: "You", avatarUrl: "/avatars/demo/you.jpg" },
	],
};

/**
 * Placeholder selector for Group Rail voice + screen share previews while testing.
 * Replace with LiveKit / WebSocket voice presence once voice channels are implemented.
 */
export function resolveGroupRailVoiceSummary(groupId: string): GroupRailVoiceSummary | null {
	void groupId;
	return PLACEHOLDER_VOICE_SUMMARY;
}
