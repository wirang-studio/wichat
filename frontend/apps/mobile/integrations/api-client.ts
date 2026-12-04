import { createApiClient } from "@wichat/api-client";
import { createMemoryTokenStorage } from "@wichat/api-client/token-storage";
import { getApiV1BaseUrl } from "@/lib/api-base-url";

// Root layout imports this module at boot so the client exists before any screen mounts.
const storage = createMemoryTokenStorage();

export const { api, ensureAccessToken, getAccessToken, setAccessToken } = createApiClient({
	getBaseUrl: getApiV1BaseUrl,
	credentials: "include",
	storage,
});
