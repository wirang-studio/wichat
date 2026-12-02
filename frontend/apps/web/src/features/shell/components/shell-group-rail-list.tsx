"use client";

import {
	DndContext,
	type DragEndEvent,
	KeyboardSensor,
	type Modifier,
	MouseSensor,
	TouchSensor,
	closestCenter,
	useSensor,
	useSensors,
} from "@dnd-kit/core";
import {
	SortableContext,
	arrayMove,
	sortableKeyboardCoordinates,
	useSortable,
	verticalListSortingStrategy,
} from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import { memo, useState } from "react";
import { useTranslation } from "react-i18next";
import { IconRailWorkspaceRow } from "@/components/layout/shell-rail/icon-rail-row";
import { SHELL_RAIL_TILE_PX } from "@/components/layout/shell-rail/shell-rail-metrics";
import {
	type createGroupRailTooltipHandle,
	GroupRailTooltipTile,
} from "@/features/shell/components/group-rail-hover-card";
import { GroupRailTileContextMenu } from "@/features/shell/components/group-rail-tile-context-menu";
import { resolveGroupRailVoiceSummary } from "@/features/shell/lib/group-rail-voice-summary";
import { groupInitials } from "@/lib/group-initials";
import { resolveGroupLogoUrl } from "@/lib/group-logo-url";
import { useReorderMyGroupsMutation } from "@/services/group/group.mutation";
import type { MyGroup } from "@/services/group/group.service";

const railLogoTileClass =
	"relative overflow-hidden border-0 bg-transparent p-0 shadow-none hover:opacity-90 select-none";

/** Lock group rail drag-and-drop to vertical reordering so tiles cannot drift into the chat sidebar. */
const restrictToVerticalAxis: Modifier = ({ transform }) => ({
	...transform,
	x: 0,
});

type ShellGroupRailListProps = {
	groups: MyGroup[];
	activeGroupId?: string;
	activeChannelId?: string;
	tooltipHandle: ReturnType<typeof createGroupRailTooltipHandle>;
	onDraggingChange?: (dragging: boolean) => void;
	onNavigate: (group: MyGroup) => void;
	onPrefetchGroup?: (groupId: string) => void;
};

type SortableGroupTileProps = {
	group: MyGroup;
	active: boolean;
	activeGroupId?: string;
	orderedGroupIds: string[];
	reorderLabel: string;
	tooltipHandle: ReturnType<typeof createGroupRailTooltipHandle>;
	onNavigate: (group: MyGroup) => void;
	onPrefetchGroup?: (groupId: string) => void;
};

function SortableGroupTile({
	group,
	active,
	activeGroupId,
	orderedGroupIds,
	reorderLabel,
	tooltipHandle,
	onNavigate,
	onPrefetchGroup,
}: SortableGroupTileProps) {
	const logoSrc = resolveGroupLogoUrl(group.logo_url);
	const [failedLogoSrc, setFailedLogoSrc] = useState<string | null>(null);
	const showLogo = Boolean(logoSrc) && failedLogoSrc !== logoSrc;
	const voiceSummary = resolveGroupRailVoiceSummary(group.id);
	const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
		id: group.id,
	});

	const style = {
		transform: CSS.Translate.toString(transform),
		transition,
		opacity: isDragging ? 0.85 : undefined,
	};

	return (
		<div
			ref={setNodeRef}
			style={style}
			className={isDragging ? "relative z-10 touch-none" : undefined}
			{...attributes}
			{...listeners}
			aria-roledescription={reorderLabel}
			onMouseEnter={() => onPrefetchGroup?.(group.id)}
		>
			<IconRailWorkspaceRow selected={active}>
				<GroupRailTileContextMenu
					group={group}
					activeGroupId={activeGroupId}
					orderedGroupIds={orderedGroupIds}
				>
					<GroupRailTooltipTile
						variant="tile"
						label={group.name}
						tooltipHandle={tooltipHandle}
						voiceSummary={voiceSummary}
						className={showLogo ? railLogoTileClass : undefined}
						aria-current={active ? "true" : undefined}
						onClick={() => onNavigate(group)}
					>
						{showLogo ? (
							/* eslint-disable-next-line @next/next/no-img-element -- Direct MinIO/object URLs avoid Next dev proxy queuing and paint synchronously from retained cache. */
							<img
								src={logoSrc}
								alt=""
								width={SHELL_RAIL_TILE_PX}
								height={SHELL_RAIL_TILE_PX}
								loading="eager"
								decoding="sync"
								fetchPriority="high"
								data-critical-img="rail"
								draggable={false}
								onError={() => setFailedLogoSrc(logoSrc)}
								className="pointer-events-none h-[var(--shell-rail-tile-size)] w-[var(--shell-rail-tile-size)] rounded-[var(--shell-rail-tile-radius)] object-cover"
							/>
						) : (
							<span className="text-sm font-semibold">{groupInitials(group.name)}</span>
						)}
					</GroupRailTooltipTile>
				</GroupRailTileContextMenu>
			</IconRailWorkspaceRow>
		</div>
	);
}

export const ShellGroupRailList = memo(function ShellGroupRailList({
	groups,
	activeGroupId,
	tooltipHandle,
	onDraggingChange,
	onNavigate,
	onPrefetchGroup,
}: ShellGroupRailListProps) {
	const { t } = useTranslation();
	const reorderMutation = useReorderMyGroupsMutation();

	const sensors = useSensors(
		useSensor(MouseSensor, { activationConstraint: { distance: 6 } }),
		useSensor(TouchSensor, { activationConstraint: { delay: 200, tolerance: 5 } }),
		useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
	);

	const onDragEnd = (event: DragEndEvent) => {
		const { active, over } = event;
		if (!over || active.id === over.id) {
			return;
		}
		const oldIndex = groups.findIndex((g) => g.id === active.id);
		const newIndex = groups.findIndex((g) => g.id === over.id);
		if (oldIndex < 0 || newIndex < 0) {
			return;
		}
		const reordered = arrayMove(groups, oldIndex, newIndex);
		reorderMutation.mutate(reordered.map((g) => g.id));
	};

	const reorderLabel = t("shell.group_rail_reorder");
	const orderedGroupIds = groups.map((g) => g.id);

	return (
		<DndContext
			sensors={sensors}
			collisionDetection={closestCenter}
			modifiers={[restrictToVerticalAxis]}
			onDragStart={() => {
				onDraggingChange?.(true);
				tooltipHandle.close();
			}}
			onDragEnd={(event) => {
				onDraggingChange?.(false);
				onDragEnd(event);
			}}
			onDragCancel={() => onDraggingChange?.(false)}
		>
			<SortableContext items={groups.map((g) => g.id)} strategy={verticalListSortingStrategy}>
				{groups.map((group) => (
					<SortableGroupTile
						key={group.id}
						group={group}
						active={group.id === activeGroupId}
						activeGroupId={activeGroupId}
						orderedGroupIds={orderedGroupIds}
						reorderLabel={reorderLabel}
						tooltipHandle={tooltipHandle}
						onNavigate={onNavigate}
						onPrefetchGroup={onPrefetchGroup}
					/>
				))}
			</SortableContext>
		</DndContext>
	);
});
