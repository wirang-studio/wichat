"use client";

import { useCallback, type ReactNode } from "react";
import { usePersistedShellRailOpen } from "@/hooks/use-persisted-shell-rail-open";
import { ShellMainPane } from "@/components/layout/shell-main-pane";
import { shellChromeBodyClass } from "@/components/layout/shell-rail/shell-rail-aside";
import { ShellRailTrack } from "@/components/layout/shell-rail/shell-rail-track";
import {
	ShellChromeProvider,
	ShellRailOpenProvider,
	useShellChrome,
} from "@/components/layout/shell-chrome-context";
import { ShellTopBar } from "@/components/layout/shell-top-bar";
import { WorkspacePanel } from "@/components/layout/workspace-panel";
import { ProductionChannelSidebar } from "@/features/channel/components/production-channel-sidebar";
import type { QuickViewId } from "@/lib/app-routes";
import { GroupOnboardingProvider } from "@/features/group/group-onboarding-provider";
import { CategorySettingsProvider } from "@/features/channel-category/category-settings/category-settings-provider";
import { ChannelSettingsProvider } from "@/features/channel/channel-settings/channel-settings-provider";
import { CreateCategoryDialogProvider } from "@/features/channel-category/create-category-dialog-provider";
import { CreateChannelDialogProvider } from "@/features/channel/create-channel-dialog-provider";
import { GroupSettingsProvider } from "@/features/group-settings/group-settings-provider";
import { InviteDialogProvider } from "@/features/invite/invite-dialog-provider";
import { useRedeemInviteFromQuery } from "@/features/invite/hooks/use-redeem-invite";
import { ShellGroupRail } from "@/features/shell/shell-group-rail";
import { ShellMembershipGate } from "@/features/shell/shell-membership-gate";

export type ShellLayoutProps = {
	children?: ReactNode;
	groupId?: string;
	channelId?: string;
	quickView?: QuickViewId;
};

function ShellInviteEffects() {
	useRedeemInviteFromQuery();
	return null;
}

function ShellRailFrame({
	groupId,
	channelId,
	inWorkspace,
	children,
}: {
	groupId?: string;
	channelId?: string;
	inWorkspace: boolean;
	children: ReactNode;
}) {
	const [railOpen, setRailOpen, suppressMotion] = usePersistedShellRailOpen();
	const { mobilePane } = useShellChrome();
	const hideRailOnMobile = inWorkspace && mobilePane === "detail";

	const toggleRail = useCallback(() => {
		setRailOpen((prev) => !prev);
	}, [setRailOpen]);

	return (
		<ShellRailOpenProvider railOpen={railOpen} onToggleRail={toggleRail}>
			<div className={shellChromeBodyClass(inWorkspace ? "relative" : undefined)}>
				<ShellTopBar
					railOpen={railOpen}
					onRailOpenChange={setRailOpen}
					hiddenOnMobile={inWorkspace}
				/>

				<ShellRailTrack
					open={railOpen}
					suppressMotion={suppressMotion}
					hideOnMobile={hideRailOnMobile}
					onOpen={() => setRailOpen(true)}
					onClose={() => setRailOpen(false)}
					rail={
						<ShellGroupRail open={railOpen} activeGroupId={groupId} activeChannelId={channelId} />
					}
				>
					<ShellMainPane
						railOpen={railOpen}
						className={
							inWorkspace
								? hideRailOnMobile
									? "border-t-0 border-l-0 rounded-none md:border-t"
									: "border-t-0 md:border-t"
								: undefined
						}
					>
						{children}
					</ShellMainPane>
				</ShellRailTrack>
			</div>
		</ShellRailOpenProvider>
	);
}

export function ShellLayout({ children, groupId, channelId, quickView }: ShellLayoutProps) {
	const inWorkspace = Boolean(groupId && (channelId || quickView));

	const workspaceContent =
		inWorkspace && groupId ? (
			<WorkspacePanel
				groupId={groupId}
				channelId={channelId}
				quickView={quickView}
				sidebar={
					<ProductionChannelSidebar
						groupId={groupId}
						activeChannelId={channelId ?? ""}
						activeQuickView={quickView}
						panelResizeHandle
					/>
				}
			>
				<ShellMembershipGate groupId={groupId}>{children}</ShellMembershipGate>
			</WorkspacePanel>
		) : (
			children
		);

	const chrome = (
		<div className="flex h-full min-h-0 w-full flex-col overflow-hidden bg-background text-foreground">
			<ShellChromeProvider groupId={groupId}>
				<ShellRailFrame groupId={groupId} channelId={channelId} inWorkspace={inWorkspace}>
					{workspaceContent}
				</ShellRailFrame>
			</ShellChromeProvider>
		</div>
	);

	return (
		<GroupOnboardingProvider>
			<InviteDialogProvider>
				<GroupSettingsProvider>
					<CategorySettingsProvider>
						<ChannelSettingsProvider>
							<CreateCategoryDialogProvider>
								<CreateChannelDialogProvider>
									<ShellInviteEffects />
									{chrome}
								</CreateChannelDialogProvider>
							</CreateCategoryDialogProvider>
						</ChannelSettingsProvider>
					</CategorySettingsProvider>
				</GroupSettingsProvider>
			</InviteDialogProvider>
		</GroupOnboardingProvider>
	);
}
