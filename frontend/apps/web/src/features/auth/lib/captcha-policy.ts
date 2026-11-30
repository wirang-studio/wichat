import type { InstancePolicy } from "@wichat/contracts/auth";

/** Fail-closed until policy is loaded. */
export function authSubmitBlocked(
	policy: InstancePolicy | undefined,
	policyReady: boolean,
): boolean {
	return !policyReady || !policy;
}
