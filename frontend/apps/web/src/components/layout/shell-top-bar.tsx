"use client";

import { CircleHelp, PanelLeft } from "lucide-react";
import { usePathname } from "next/navigation";
import { useTranslation } from "react-i18next";
import { ShellSearchInput } from "@/components/layout/shell-search-input";
import {
	WorkspaceHeaderIconButton,
	workspaceHeaderIconClass,
} from "@/components/layout/workspace-header-icon-button";
import { APP_DISCOVERY_PATH } from "@/lib/app-routes";
import { cn } from "@/lib/utils";

const HELP_URL = "https://www.linkedin.com/in/putra-rama-setiawan/";

function openHelpPage() {
	window.open(HELP_URL, "_blank", "noopener,noreferrer");
}

type ShellTopBarProps = {
	railOpen: boolean;
	onRailOpenChange: (open: boolean) => void;
	/** Hide TopBar on mobile (< md) when workspace renders its own sidebar/conversation headers. */
	hiddenOnMobile?: boolean;
	className?: string;
};

export function ShellTopBar({
	railOpen,
	onRailOpenChange,
	hiddenOnMobile = false,
	className,
}: ShellTopBarProps) {
	const { t } = useTranslation();
	const pathname = usePathname();
	const mobileTitle = pathname === APP_DISCOVERY_PATH ? t("shell.discovery") : "";

	return (
		<header
			className={cn(
				"grid shrink-0 grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-2 bg-transparent px-3 pt-[calc(0.375rem+env(safe-area-inset-top))] pb-1.5 text-sidebar-foreground md:grid-cols-[1fr_minmax(0,min(54vw,32rem))_1fr] md:gap-3 md:px-4 md:py-1.5 lg:grid-cols-[1fr_minmax(0,min(56vw,40rem))_1fr]",
				hiddenOnMobile && "hidden md:grid",
				className,
			)}
		>
			<div className="flex min-w-0 items-center gap-2">
				<WorkspaceHeaderIconButton
					aria-label={railOpen ? t("shell.hide_rail") : t("shell.show_rail")}
					aria-pressed={railOpen}
					aria-expanded={railOpen}
					onClick={() => onRailOpenChange(!railOpen)}
				>
					<PanelLeft className={workspaceHeaderIconClass} strokeWidth={2} />
				</WorkspaceHeaderIconButton>
				{mobileTitle ? (
					<span className="truncate select-none text-[15px] font-bold tracking-tight text-sidebar-foreground md:hidden">
						{mobileTitle}
					</span>
				) : null}
			</div>

			<ShellSearchInput className="hidden min-w-0 w-full max-w-full justify-self-stretch md:block" />

			<div className="flex items-center justify-end gap-1">
				<ShellSearchInput variant="icon" className="md:hidden" />

				{/* Tablet & Desktop (>= md): direct Help button */}
				<WorkspaceHeaderIconButton
					aria-label="Help"
					className="hidden md:inline-flex"
					onClick={openHelpPage}
				>
					<CircleHelp className={workspaceHeaderIconClass} strokeWidth={2} />
				</WorkspaceHeaderIconButton>
			</div>
		</header>
	);
}
