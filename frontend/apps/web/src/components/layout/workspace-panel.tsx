"use client";

import {
	cloneElement,
	isValidElement,
	useEffect,
	type CSSProperties,
	type ReactElement,
	type ReactNode,
} from "react";
import { MobileWorkspaceSidebarHeader } from "@/components/layout/mobile-workspace-sidebar-header";
import { ChannelSidebar } from "@/components/layout/channel-sidebar";
import { useShellChrome } from "@/components/layout/shell-chrome-context";
import { ShellUserDock } from "@/components/layout/shell-user-dock";
import {
	WorkspacePanelHeaderRow,
	WorkspaceSidebarHeaderCell,
} from "@/components/layout/workspace-panel-header-row";
import { WorkspaceSidebarResizeHandle } from "@/components/layout/workspace-sidebar-resize-handle";
import {
	CHANNEL_SIDEBAR_MIN_WIDTH,
	useResizableSidebarWidth,
} from "@/hooks/use-resizable-sidebar-width";
import type { QuickViewId } from "@/lib/app-routes";

type WorkspacePanelProps = {
	children: ReactNode;
	onOpenSidebar?: () => void;
	groupId?: string;
	channelId?: string;
	quickView?: QuickViewId;
	/** Production channel list; defaults to mock `ChannelSidebar` for `/dev/chat-ui`. */
	sidebar?: ReactNode;
};

type SidebarWidthProps = {
	width?: number;
	panelResizeHandle?: boolean;
};

function sidebarWithPanelWidth(sidebar: ReactNode, width: number): ReactNode {
	if (!isValidElement(sidebar)) {
		return sidebar;
	}
	return cloneElement(sidebar as ReactElement<SidebarWidthProps>, {
		width,
		panelResizeHandle: false,
	});
}

export function WorkspacePanel({
	children,
	onOpenSidebar,
	groupId,
	channelId,
	quickView,
	sidebar,
}: WorkspacePanelProps) {
	const { setSidebarWidth, mobilePane } = useShellChrome();
	const { width, onResizePointerDown } = useResizableSidebarWidth(true, CHANNEL_SIDEBAR_MIN_WIDTH);

	useEffect(() => {
		setSidebarWidth(width);
	}, [width, setSidebarWidth]);

	const sidebarNode =
		sidebar != null ? (
			sidebarWithPanelWidth(sidebar, width)
		) : (
			<ChannelSidebar layout="list" width={width} panelResizeHandle />
		);

	const isMentionsSplit = quickView === "mentions";

	return (
		<div className="relative flex h-full min-h-0 min-w-0 flex-col overflow-hidden">
			{!isMentionsSplit ? (
				<WorkspacePanelHeaderRow
					onOpenSidebar={onOpenSidebar}
					groupId={groupId}
					channelId={channelId}
					quickView={quickView}
				/>
			) : null}
			<div className="flex min-h-0 min-w-0 flex-1">
				<div
					className={
						mobilePane === "detail"
							? "hidden h-full min-h-0 flex-col md:flex md:w-[var(--sidebar-w)] md:flex-none md:shrink-0"
							: "flex h-full min-h-0 w-full flex-1 flex-col md:w-[var(--sidebar-w)] md:flex-none md:shrink-0"
					}
					style={{ "--sidebar-w": `${width}px` } as CSSProperties}
				>
					<MobileWorkspaceSidebarHeader groupId={groupId} className="md:hidden" />
					{isMentionsSplit ? (
						<WorkspaceSidebarHeaderCell
							groupId={groupId}
							className="hidden h-[46px] w-full shrink-0 items-center border-b border-b-black bg-sidebar md:flex md:border-r md:border-r-sidebar-border"
						/>
					) : null}
					<div className="min-h-0 flex-1">{sidebarNode}</div>
				</div>
				<div
					className={
						mobilePane === "detail"
							? "flex min-h-0 min-w-0 flex-1 flex-col bg-chat-surface"
							: "hidden min-h-0 min-w-0 flex-1 flex-col bg-chat-surface md:flex"
					}
				>
					{children}
				</div>
			</div>
			<ShellUserDock />
			<WorkspaceSidebarResizeHandle
				sidebarWidth={width}
				className="hidden md:block"
				onPointerDown={onResizePointerDown}
			/>
		</div>
	);
}
