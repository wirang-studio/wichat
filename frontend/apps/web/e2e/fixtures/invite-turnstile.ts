/** Cloudflare Turnstile always-pass token when gateway uses test secret keys. */
export const E2E_TURNSTILE_DUMMY = "XXXX.DUMMY.TOKEN.XXXX";

function isTurnstileEnabledForE2E(): boolean {
	return process.env.NEXT_PUBLIC_TURNSTILE_ENABLED === "true";
}

export async function e2eTurnstileQuery(): Promise<string> {
	if (!isTurnstileEnabledForE2E()) {
		return "";
	}
	const token = process.env.E2E_TURNSTILE_TOKEN?.trim() || E2E_TURNSTILE_DUMMY;
	return token ? `&turnstile_token=${encodeURIComponent(token)}` : "";
}

export async function e2eTurnstileBody(): Promise<Record<string, string>> {
	if (!isTurnstileEnabledForE2E()) {
		return {};
	}
	const token = process.env.E2E_TURNSTILE_TOKEN?.trim() || E2E_TURNSTILE_DUMMY;
	return token ? { turnstile_token: token } : {};
}
