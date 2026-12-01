import { env } from "@/lib/env";

/** Public Turnstile site key when `NEXT_PUBLIC_TURNSTILE_ENABLED=true`, else empty. */
export function getTurnstileSiteKey(): string {
	if (env.NEXT_PUBLIC_TURNSTILE_ENABLED !== "true") {
		return "";
	}
	return env.NEXT_PUBLIC_TURNSTILE_SITE_KEY?.trim() ?? "";
}

/** Fail-closed when Turnstile is enabled on the client and no token has been solved yet. */
export function authSubmitBlocked(turnstileToken: string): boolean {
	const siteKey = getTurnstileSiteKey();
	return siteKey !== "" && turnstileToken.trim() === "";
}
