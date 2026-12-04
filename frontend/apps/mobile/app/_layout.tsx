import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { Stack } from "expo-router";
import { useState } from "react";
// Api client — createApiClient() runs when this module loads (integrations/api-client.ts).
import "@/integrations/api-client";

export default function RootLayout() {
	const [queryClient] = useState(
		() =>
			new QueryClient({
				defaultOptions: {
					queries: {
						retry: 1,
					},
				},
			}),
	);

	return (
		<QueryClientProvider client={queryClient}>
			<Stack
				screenOptions={{
					headerShown: true,
					title: "WiChat",
				}}
			/>
		</QueryClientProvider>
	);
}
