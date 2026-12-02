"use client";

import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from "react";
import { SHELL_RAIL_WIDTH_PX } from "@/components/layout/shell-rail/shell-rail-metrics";
import { CHANNEL_SIDEBAR_MIN_WIDTH } from "@/hooks/use-resizable-sidebar-width";

/** Icon rail column width in px — derived from tile + insets. */
export const ICON_RAIL_WIDTH_PX = SHELL_RAIL_WIDTH_PX;

type ShellChromeContextValue = {
	sidebarWidth: number;
	setSidebarWidth: (width: number) => void;
	/** Sidebar filter chevron / extra row open — chat pinned bar uses zen column when true. */
	sidebarFilterExpanded: boolean;
	setSidebarFilterExpanded: (expanded: boolean) => void;
	/** Right-hand details / member panel open on desktop workspace. */
	memberPanelOpen: boolean;
	setMemberPanelOpen: (open: boolean) => void;
	toggleMemberPanel: () => void;
};

const ShellChromeContext = createContext<ShellChromeContextValue | null>(null);
const ShellRailOpenContext = createContext<boolean>(true);

export function ShellRailOpenProvider({
	railOpen,
	children,
}: {
	railOpen: boolean;
	children: ReactNode;
}) {
	return <ShellRailOpenContext.Provider value={railOpen}>{children}</ShellRailOpenContext.Provider>;
}

export function useShellRailOpen() {
	return useContext(ShellRailOpenContext);
}

export function ShellChromeProvider({ children }: { children: ReactNode }) {
	const [sidebarWidth, setSidebarWidth] = useState(CHANNEL_SIDEBAR_MIN_WIDTH);
	const [sidebarFilterExpanded, setSidebarFilterExpanded] = useState(false);
	const [memberPanelOpen, setMemberPanelOpen] = useState(true);
	const toggleMemberPanel = useCallback(() => {
		setMemberPanelOpen((prev) => !prev);
	}, []);

	const value = useMemo(
		() => ({
			sidebarWidth,
			setSidebarWidth,
			sidebarFilterExpanded,
			setSidebarFilterExpanded,
			memberPanelOpen,
			setMemberPanelOpen,
			toggleMemberPanel,
		}),
		[sidebarWidth, sidebarFilterExpanded, memberPanelOpen, toggleMemberPanel],
	);

	return <ShellChromeContext.Provider value={value}>{children}</ShellChromeContext.Provider>;
}

export function useShellChrome() {
	const ctx = useContext(ShellChromeContext);
	if (!ctx) {
		throw new Error("useShellChrome must be used within ShellChromeProvider");
	}
	return ctx;
}
