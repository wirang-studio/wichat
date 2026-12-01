"use client";

import { useState } from "react";
import { authSubmitBlocked, getTurnstileSiteKey } from "@/features/auth/lib/captcha-policy";

/** Turnstile state for invite create/preview/redeem calls when Turnstile is enabled. */
export function useInviteTurnstile(active: boolean) {
	const [token, setToken] = useState("");
	const [resetKey, setResetKey] = useState(0);

	const siteKey = getTurnstileSiteKey();
	const blocked = active && authSubmitBlocked(token);
	const turnstileField = token.trim() !== "" ? token.trim() : undefined;

	const bumpReset = () => setResetKey((key) => key + 1);

	return {
		siteKey,
		token,
		setToken,
		resetKey,
		bumpReset,
		captchaReady: active && !blocked,
		turnstileField,
	};
}
