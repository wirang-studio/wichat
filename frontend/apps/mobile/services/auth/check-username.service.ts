import { CheckUsernameResponseSchema } from "@wichat/contracts/auth";
import { api } from "@/integrations/api-client";

/** Unauthenticated availability check — same contract as web register flow. */
export async function checkUsername(username: string) {
	const params = new URLSearchParams({ username });
	return api.get(`/users/check-username?${params.toString()}`, CheckUsernameResponseSchema);
}
