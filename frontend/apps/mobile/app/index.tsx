import { useQuery } from "@tanstack/react-query";
import { StatusBar } from "expo-status-bar";
import { ActivityIndicator, StyleSheet, Text, View } from "react-native";
import { getApiOrigin } from "@/lib/api-base-url";
import { checkUsername } from "@/services/auth/check-username.service";

const PROBE_USERNAME = "wichat";

export default function HomeScreen() {
	const apiOrigin = getApiOrigin();

	const probe = useQuery({
		queryKey: ["check-username", PROBE_USERNAME],
		queryFn: () => checkUsername(PROBE_USERNAME),
		staleTime: 60_000,
	});

	return (
		<View style={styles.container}>
			<StatusBar style="auto" />
			<Text style={styles.title}>WiChat</Text>
			<Text style={styles.lead}>Mobile client scaffold (Expo Router + TanStack Query).</Text>
			<View style={styles.card}>
				<Text style={styles.label}>API origin</Text>
				<Text style={styles.value}>{apiOrigin}</Text>
				<Text style={styles.hint}>
					REST calls use <Text style={styles.mono}>/api/v1</Text> on this host via
					@wichat/api-client.
				</Text>
			</View>
			<View style={styles.card}>
				<Text style={styles.label}>Gateway probe</Text>
				<Text style={styles.hint}>
					GET /users/check-username (unauthenticated, {"{ data }"} envelope).
				</Text>
				{probe.isPending ? (
					<ActivityIndicator style={styles.spinner} />
				) : probe.isError ? (
					<Text style={styles.error}>
						Unavailable — is api-gateway running at {apiOrigin}? ({probe.error.message})
					</Text>
				) : (
					<Text style={styles.value}>
						@{PROBE_USERNAME}: {probe.data.available ? "available" : "taken"} (
						{probe.data.normalized})
					</Text>
				)}
			</View>
			<Text style={styles.footer}>
				Auth, chat, and push are not built yet. Next slice: sign-in flow and session via memory
				token storage.
			</Text>
			{/* TODO(auth): wire login/register mutations and session query (GET /auth/me) after auth UI exists. */}
		</View>
	);
}

const styles = StyleSheet.create({
	container: {
		flex: 1,
		padding: 24,
		paddingTop: 16,
		backgroundColor: "#f8fafc",
	},
	title: {
		fontSize: 28,
		fontWeight: "700",
		color: "#0f172a",
		marginBottom: 8,
	},
	lead: {
		fontSize: 16,
		color: "#475569",
		marginBottom: 20,
	},
	card: {
		backgroundColor: "#ffffff",
		borderRadius: 12,
		padding: 16,
		marginBottom: 12,
		borderWidth: 1,
		borderColor: "#e2e8f0",
	},
	label: {
		fontSize: 13,
		fontWeight: "600",
		color: "#64748b",
		textTransform: "uppercase",
		letterSpacing: 0.5,
		marginBottom: 6,
	},
	value: {
		fontSize: 15,
		color: "#0f172a",
		fontFamily: "monospace",
	},
	mono: {
		fontFamily: "monospace",
	},
	hint: {
		fontSize: 14,
		color: "#64748b",
		marginTop: 8,
		lineHeight: 20,
	},
	error: {
		fontSize: 14,
		color: "#b91c1c",
		marginTop: 8,
		lineHeight: 20,
	},
	spinner: {
		marginTop: 12,
	},
	footer: {
		fontSize: 14,
		color: "#64748b",
		marginTop: 8,
		lineHeight: 22,
	},
});
