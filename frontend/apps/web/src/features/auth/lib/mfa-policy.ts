import { env } from "@/lib/env";

/** Whether MFA UI should be shown (defaults to false when `NEXT_PUBLIC_MFA_ENABLED` is unset). */
export function isMfaFeatureEnabled(): boolean {
	return env.NEXT_PUBLIC_MFA_ENABLED === "true";
}
