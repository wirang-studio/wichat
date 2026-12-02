/** Default signed-in discovery / fallback hub when no group is selected. */
export const APP_DISCOVERY_PATH = "/discover";

/** Alias for `APP_DISCOVERY_PATH` (legacy `/home` redirects to `/discover`). */
export const APP_HOME_PATH = APP_DISCOVERY_PATH;

export const APP_DOWNLOADS_PATH = "/downloads";

export type QuickViewId = "mentions" | "discover" | "drafts" | "members";

export const QUICK_VIEW_IDS: readonly QuickViewId[] = [
	"mentions",
	"discover",
	"drafts",
	"members",
] as const;

export function isQuickViewId(value: string): value is QuickViewId {
	return (QUICK_VIEW_IDS as readonly string[]).includes(value);
}

/** groupId and channelId are 24-char public ids (see publicEntityIdSchema in @wichat/contracts). */
export function channelPath(groupId: string, channelId: string) {
	return `/channel/${encodeURIComponent(groupId)}/${encodeURIComponent(channelId)}`;
}

export function quickViewPath(groupId: string, view: QuickViewId) {
	return `/channel/${encodeURIComponent(groupId)}/view/${view}`;
}
