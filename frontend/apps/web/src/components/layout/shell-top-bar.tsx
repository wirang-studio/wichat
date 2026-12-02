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
				"grid shrink-0 grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-2 bg-transparent px-3 py-1.5 text-sidebar-foreground sm:grid-cols-[1fr_minmax(0,min(58vw,40rem))_1fr] md:gap-3 md:px-4",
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
				<span className="truncate select-none [font-family:var(--font-serif,Georgia,serif)] text-[19px] leading-none font-normal tracking-tight text-foreground sm:hidden">
					WiChat
				</span>
			</div>

			<ShellSearchInput className="hidden min-w-0 w-full max-w-full justify-self-stretch sm:block" />

			<div className="flex items-center justify-end gap-1">
				<ShellSearchInput variant="icon" className="sm:hidden" />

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
								<Menu.Item
									className={menuItemClass}
									onClick={() =>
										window.open(
											"https://www.linkedin.com/in/putra-rama-setiawan/",
											"_blank",
											"noopener,noreferrer",
										)
									}
								>
									<CircleHelp className="size-4 shrink-0 opacity-70" aria-hidden />
									<span>Help</span>
								</Menu.Item>
							</Menu.Popup>
						</WiChatMenuPositioner>
					</Menu.Portal>
				</Menu.Root>
			</div>
		</header>
	);
}
