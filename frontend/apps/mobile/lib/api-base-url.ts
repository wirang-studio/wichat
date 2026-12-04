const DEFAULT_API_ORIGIN = "http://localhost:3000";

/**
 * Public API gateway origin (no path). Uses EXPO_PUBLIC_API_URL when set.
 *
 * On a physical device, `localhost` is the phone — point EXPO_PUBLIC_API_URL at your
 * machine's LAN IP (or tunneled host), not `http://localhost:3000`.
 */
export function getApiOrigin(): string {
	const raw = process.env.EXPO_PUBLIC_API_URL?.trim();
	return raw && raw.length > 0 ? raw.replace(/\/$/, "") : DEFAULT_API_ORIGIN;
}

export function getApiV1BaseUrl(): string {
	return `${getApiOrigin()}/api/v1`;
}
