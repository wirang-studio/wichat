"use client";

import { Menu } from "@base-ui/react/menu";
import { CircleHelp, Menu as MenuIcon, PanelLeft } from "lucide-react";
import { useTranslation } from "react-i18next";
import { ShellSearchInput } from "@/components/layout/shell-search-input";
import {
	WorkspaceHeaderIconButton,
	workspaceHeaderIconClass,
} from "@/components/layout/workspace-header-icon-button";
import { WiChatMenuPositioner } from "@/components/ui/menu-positioner";
import { menuItemClass, menuPopupClass } from "@/lib/menu-chrome";
import { cn } from "@/lib/utils";

const HELP_URL = "https://www.linkedin.com/in/putra-rama-setiawan/";

function openHelpPage() {
	window.open(HELP_URL, "_blank", "noopener,noreferrer");
}

type ShellTopBarProps = {
	railOpen: boolean;
	onRailOpenChange: (open: boolean) => void;
	className?: string;
};

export function ShellTopBar({ railOpen, onRailOpenChange, className }: ShellTopBarProps) {
	const { t } = useTranslation();

	return (
		<header
			className={cn(
				"grid shrink-0 grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-2 bg-transparent px-3 py-1.5 text-sidebar-foreground md:grid-cols-[1fr_minmax(0,min(54vw,32rem))_1fr] md:gap-3 md:px-4 lg:grid-cols-[1fr_minmax(0,min(56vw,40rem))_1fr]",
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
				<span className="truncate select-none [font-family:var(--font-serif,Georgia,serif)] text-[19px] leading-none font-normal tracking-tight text-foreground md:hidden">
					WiChat
				</span>
			</div>

			<ShellSearchInput className="hidden min-w-0 w-full max-w-full justify-self-stretch md:block" />

			<div className="flex items-center justify-end gap-1">
				<ShellSearchInput variant="icon" className="md:hidden" />

				{/* Mobile (< md): compact 3-strip menu holding Help */}
				<div className="md:hidden">
					<Menu.Root modal={false}>
						<Menu.Trigger
							render={
								<WorkspaceHeaderIconButton aria-label="Menu">
									<MenuIcon className={workspaceHeaderIconClass} strokeWidth={2} />
								</WorkspaceHeaderIconButton>
							}
						/>
						<Menu.Portal>
							<WiChatMenuPositioner side="bottom" align="end" sideOffset={6}>
								<Menu.Popup className={cn(menuPopupClass, "min-w-[10.5rem]")}>
									<Menu.Item className={menuItemClass} onClick={openHelpPage}>
										<CircleHelp className="size-4 shrink-0 opacity-70" aria-hidden />
										<span>Help</span>
									</Menu.Item>
								</Menu.Popup>
							</WiChatMenuPositioner>
						</Menu.Portal>
					</Menu.Root>
				</div>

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
