"use client";

import {
	createContext,
	useCallback,
	useContext,
	useEffect,
	useMemo,
	useState,
	type ReactNode,
} from "react";
import { SHELL_RAIL_WIDTH_PX } from "@/components/layout/shell-rail/shell-rail-metrics";
import { CHANNEL_SIDEBAR_MIN_WIDTH } from "@/hooks/use-resizable-sidebar-width";

/** Icon rail column width in px — derived from tile + insets. */
export const ICON_RAIL_WIDTH_PX = SHELL_RAIL_WIDTH_PX;

export type MobileWorkspacePane = "sidebar" | "detail";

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
	/** Active single-column pane on mobile (< md). */
	mobilePane: MobileWorkspacePane;
	setMobilePane: (pane: MobileWorkspacePane) => void;
};

const ShellChromeContext = createContext<ShellChromeContextValue | null>(null);
const ShellRailOpenContext = createContext<boolean>(true);
const ShellRailToggleContext = createContext<(() => void) | null>(null);

export function ShellRailOpenProvider({
	railOpen,
	onToggleRail,
	children,
}: {
	railOpen: boolean;
	onToggleRail?: () => void;
	children: ReactNode;
}) {
	return (
		<ShellRailOpenContext.Provider value={railOpen}>
			<ShellRailToggleContext.Provider value={onToggleRail ?? null}>
				{children}
			</ShellRailToggleContext.Provider>
		</ShellRailOpenContext.Provider>
	);
}

export function useShellRailOpen() {
	return useContext(ShellRailOpenContext);
}

export function useShellRailToggle() {
	return useContext(ShellRailToggleContext);
}

export function ShellChromeProvider({
	groupId,
	children,
}: {
	groupId?: string;
	children: ReactNode;
}) {
	const [sidebarWidth, setSidebarWidth] = useState(CHANNEL_SIDEBAR_MIN_WIDTH);
	const [sidebarFilterExpanded, setSidebarFilterExpanded] = useState(false);
	const [memberPanelOpen, setMemberPanelOpen] = useState(true);
	const [mobilePaneState, setMobilePaneState] = useState<{
		groupId: string | undefined;
		pane: MobileWorkspacePane;
	}>({ groupId, pane: "sidebar" });
	const mobilePane: MobileWorkspacePane =
		mobilePaneState.groupId === groupId ? mobilePaneState.pane : "sidebar";
	const setMobilePane = useCallback(
		(pane: MobileWorkspacePane) => {
			setMobilePaneState({ groupId, pane });
		},
		[groupId],
	);
	const toggleMemberPanel = useCallback(() => {
		setMemberPanelOpen((prev) => !prev);
	}, []);

	useEffect(() => {
		const mql = window.matchMedia("(max-width: 767px)");
		const handleChange = (event: MediaQueryListEvent) => {
			if (!event.matches) {
				setMobilePaneState({ groupId, pane: "sidebar" });
			}
		};
		const handlePopState = () => {
			if (!mql.matches) {
				return;
			}
			const isMentionsView = window.location.pathname.endsWith("/view/mentions");
			setMobilePaneState({ groupId, pane: isMentionsView ? "detail" : "sidebar" });
		};
		mql.addEventListener("change", handleChange);
		window.addEventListener("popstate", handlePopState);
		return () => {
			mql.removeEventListener("change", handleChange);
			window.removeEventListener("popstate", handlePopState);
		};
	}, [groupId]);

	const value = useMemo(
		() => ({
			sidebarWidth,
			setSidebarWidth,
			sidebarFilterExpanded,
			setSidebarFilterExpanded,
			memberPanelOpen,
			setMemberPanelOpen,
			toggleMemberPanel,
			mobilePane,
			setMobilePane,
		}),
		[
			sidebarWidth,
			sidebarFilterExpanded,
			memberPanelOpen,
			toggleMemberPanel,
			mobilePane,
			setMobilePane,
		],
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

export function useOptionalShellChrome() {
	return useContext(ShellChromeContext);
}
