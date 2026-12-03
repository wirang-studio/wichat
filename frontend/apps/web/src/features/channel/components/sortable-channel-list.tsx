"use client";

import {
	DndContext,
	type DragEndEvent,
	KeyboardSensor,
	PointerSensor,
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
import type { Channel } from "@wichat/contracts/chat/channel";
import type { ChannelCategory } from "@wichat/contracts/chat/channel-category";
import { ChannelListIcon } from "@/components/layout/channel-list-icon";
import { SidebarChannelContextMenu } from "@/components/layout/channel-sidebar/sidebar-channel-context-menu";
import { SidebarChannelRow } from "@/components/layout/channel-sidebar/sidebar-channel-row";
import { SidebarFullRow } from "@/components/layout/channel-sidebar/sidebar-full-row";
import { sidebarNestedListClass } from "@/components/layout/channel-sidebar/sidebar-nav-styles";
import { formatChannelDisplayName } from "@/features/channel/lib/channel-display";
import type { ResolvedSidebarViewMode } from "@/lib/sidebar-view-mode-storage";

export type SortableChannelRowProps = {
	channel: Channel;
	viewMode?: ResolvedSidebarViewMode;
	selfUserId?: string;
	categories?: readonly ChannelCategory[];
	categoryId?: string;
	selected: boolean;
	disabled: boolean;
	canManage?: boolean;
	isFirstInCategory?: boolean;
	isLastInCategory?: boolean;
	activeMenuId: string | null;
	onActiveMenuIdChange: (id: string | null) => void;
	onSelect: () => void;
	onPrefetch?: () => void;
	onPrefetchIntent?: () => void;
	onInvite?: () => void;
	onMoveToCategory?: (targetCategoryId: string | null) => void;
	onMoveToFirstInCategory?: () => void;
	onMoveToLastInCategory?: () => void;
	onEditChannel?: () => void;
	onDuplicateChannel?: () => void;
	onCreateChannel?: () => void;
	onDeleteChannel?: () => void;
};

export function SortableChannelRow({
	channel,
	viewMode = "compact",
	selfUserId,
	categories = [],
	categoryId,
	selected,
	disabled,
	canManage = false,
	isFirstInCategory = false,
	isLastInCategory = false,
	activeMenuId,
	onActiveMenuIdChange,
	onSelect,
	onPrefetch,
	onPrefetchIntent,
	onInvite,
	onMoveToCategory,
	onMoveToFirstInCategory,
	onMoveToLastInCategory,
	onEditChannel,
	onDuplicateChannel,
	onCreateChannel,
	onDeleteChannel,
}: SortableChannelRowProps) {
	const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
		id: channel.id,
		disabled,
		data: { type: "channel", channelId: channel.id, categoryId: categoryId ?? "" },
	});

	const style = {
		transform: CSS.Translate.toString(transform),
		transition,
		opacity: isDragging ? 0.35 : undefined,
	};

	return (
		<div
			ref={setNodeRef}
			style={style}
			className={disabled ? undefined : "touch-none"}
			{...(disabled ? {} : attributes)}
			{...(disabled ? {} : listeners)}
		>
			<SidebarChannelContextMenu
				channel={channel}
				categories={categories}
				canManage={canManage}
				isFirstInCategory={isFirstInCategory}
				isLastInCategory={isLastInCategory}
				onInvite={onInvite}
				onMoveToCategory={onMoveToCategory}
				onMoveToFirstInCategory={onMoveToFirstInCategory}
				onMoveToLastInCategory={onMoveToLastInCategory}
				onEditChannel={onEditChannel}
				onDuplicateChannel={onDuplicateChannel}
				onCreateChannel={onCreateChannel}
				onDeleteChannel={onDeleteChannel}
			>
				{viewMode === "full" ? (
					<SidebarFullRow
						menuId={`ch-${channel.id}`}
						activeMenuId={activeMenuId}
						onActiveMenuIdChange={onActiveMenuIdChange}
						icon={
							<ChannelListIcon
								type={channel.type}
								channelName={channel.name}
								imageUrl={channel.image_url}
								variant="header"
							/>
						}
						label={formatChannelDisplayName(channel.name)}
						lastMessage={channel.last_message}
						selfUserId={selfUserId}
						selected={selected}
						onSelect={onSelect}
						onPrefetch={onPrefetch}
						onPrefetchIntent={onPrefetchIntent}
					/>
				) : (
					<SidebarChannelRow
						menuId={`ch-${channel.id}`}
						activeMenuId={activeMenuId}
						onActiveMenuIdChange={onActiveMenuIdChange}
						unread={(channel.unread_count ?? 0) > 0 && !selected}
						icon={
							<ChannelListIcon
								type={channel.type}
								channelName={channel.name}
								imageUrl={channel.image_url}
							/>
						}
						label={formatChannelDisplayName(channel.name)}
						selected={selected}
						onSelect={onSelect}
						onPrefetch={onPrefetch}
						onPrefetchIntent={onPrefetchIntent}
					/>
				)}
			</SidebarChannelContextMenu>
		</div>
	);
}

type SortableChannelListProps = {
	channels: Channel[];
	activeChannelId: string;
	hasActiveQuickView: boolean;
	canReorder: boolean;
	activeMenuId: string | null;
	onActiveMenuIdChange: (id: string | null) => void;
	onSelectChannel: (channelId: string) => void;
	onPrefetchChannel?: (channelId: string) => void;
	onReorder: (channelIds: string[]) => void;
};

export function SortableChannelList({
	channels,
	activeChannelId,
	hasActiveQuickView,
	canReorder,
	activeMenuId,
	onActiveMenuIdChange,
	onSelectChannel,
	onPrefetchChannel,
	onReorder,
}: SortableChannelListProps) {
	const sensors = useSensors(
		useSensor(PointerSensor, { activationConstraint: { distance: 8 } }),
		useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
	);

	const onDragEnd = (event: DragEndEvent) => {
		const { active, over } = event;
		if (!over || active.id === over.id) {
			return;
		}
		const oldIndex = channels.findIndex((c) => c.id === active.id);
		const newIndex = channels.findIndex((c) => c.id === over.id);
		if (oldIndex < 0 || newIndex < 0) {
			return;
		}
		const reordered = arrayMove(channels, oldIndex, newIndex);
		onReorder(reordered.map((c) => c.id));
	};

	const list = (
		<div className={sidebarNestedListClass}>
			{channels.map((ch) => (
				<SortableChannelRow
					key={ch.id}
					channel={ch}
					selected={!hasActiveQuickView && ch.id === activeChannelId}
					disabled={!canReorder}
					activeMenuId={activeMenuId}
					onActiveMenuIdChange={onActiveMenuIdChange}
					onSelect={() => onSelectChannel(ch.id)}
					onPrefetch={onPrefetchChannel ? () => onPrefetchChannel(ch.id) : undefined}
				/>
			))}
		</div>
	);

	if (!canReorder) {
		return list;
	}

	return (
		<DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={onDragEnd}>
			<SortableContext items={channels.map((c) => c.id)} strategy={verticalListSortingStrategy}>
				{list}
			</SortableContext>
		</DndContext>
	);
}
