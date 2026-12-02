"use client";

import { Tooltip as TooltipPrimitive } from "@base-ui/react/tooltip";
import { Plus } from "lucide-react";
import { useState } from "react";
import { WiStudioLogoMark } from "@/components/brand/wistudio-logo-mark";
import {
	IconRailActionRow,
	IconRailWorkspaceRow,
} from "@/components/layout/shell-rail/icon-rail-row";
import {
	shellRailAsideClass,
	shellRailAsideInnerClass,
	shellRailChromeState,
} from "@/components/layout/shell-rail/shell-rail-aside";
import { SHELL_RAIL_TILE_PX } from "@/components/layout/shell-rail/shell-rail-metrics";
import {
	createGroupRailTooltipHandle,
	GroupRailHoverTooltip,
	GroupRailTooltipTile,
} from "@/features/shell/components/group-rail-hover-card";
import { resolveGroupRailVoiceSummary } from "@/features/shell/lib/group-rail-voice-summary";

const railLogoTileClass =
	"relative overflow-hidden border-0 bg-transparent p-0 shadow-none hover:opacity-90";

type RailWorkspaceId = "wistudio";

type IconRailProps = {
	open: boolean;
};

export function IconRail({ open }: IconRailProps) {
	const [activeWorkspace, setActiveWorkspace] = useState<RailWorkspaceId>("wistudio");
	const [tooltipHandle] = useState(createGroupRailTooltipHandle);
	const demoVoiceSummary = resolveGroupRailVoiceSummary("wistudio");

	return (
		<TooltipPrimitive.Provider delay={0} closeDelay={0}>
			<aside
				className={shellRailAsideClass()}
				data-state={shellRailChromeState(open)}
				aria-label="Workspaces"
				aria-hidden={!open}
			>
				<div className={shellRailAsideInnerClass()}>
					<IconRailWorkspaceRow selected={activeWorkspace === "wistudio"}>
						<GroupRailTooltipTile
							variant="tile"
							label="WiStudio"
							tooltipHandle={tooltipHandle}
							voiceSummary={demoVoiceSummary}
							className={railLogoTileClass}
							aria-current={activeWorkspace === "wistudio" ? "true" : undefined}
							onClick={() => setActiveWorkspace("wistudio")}
						>
							<WiStudioLogoMark size={SHELL_RAIL_TILE_PX} />
						</GroupRailTooltipTile>
					</IconRailWorkspaceRow>
					<IconRailActionRow>
						<GroupRailTooltipTile
							variant="muted"
							label="Add workspace"
							tooltipHandle={tooltipHandle}
						>
							<Plus aria-hidden className="size-[18px]" strokeWidth={2} />
						</GroupRailTooltipTile>
					</IconRailActionRow>
				</div>
			</aside>
			<GroupRailHoverTooltip handle={tooltipHandle} />
		</TooltipPrimitive.Provider>
	);
}
