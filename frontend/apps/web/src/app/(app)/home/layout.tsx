import { ChannelNavigationProvider } from "@/features/channel/channel-navigation-provider";
import { ShellLayout } from "@/features/shell/shell-layout";

export default function HomeShellLayout({ children }: { children: React.ReactNode }) {
	return (
		<ChannelNavigationProvider>
			<ShellLayout>{children}</ShellLayout>
		</ChannelNavigationProvider>
	);
}
