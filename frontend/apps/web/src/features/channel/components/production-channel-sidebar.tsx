"use client";

import {
	type CollisionDetection,
	DndContext,
	type DragEndEvent,
	type DragOverEvent,
	DragOverlay,
	type DragStartEvent,
	KeyboardSensor,
	PointerSensor,
	closestCenter,
	pointerWithin,
	useSensor,
	useSensors,
} from "@dnd-kit/core";
import {
	SortableContext,
	arrayMove,
	sortableKeyboardCoordinates,
	verticalListSortingStrategy,
} from "@dnd-kit/sortable";
import {
	type Channel,
	type ChannelsList,
	creatableChannelKindSchema,
} from "@wichat/contracts/chat/channel";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { AtSign, CircleDashed, Clock, Compass, FileText, LayoutGrid, Users } from "lucide-react";
import { useRouter } from "next/navigation";
import { useChannelNavigation } from "@/features/channel/channel-navigation-provider";
import { groupMentionsUnreadCountQueryOpts } from "@/services/mentions/mentions.query";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { toast } from "sonner";
import { ChannelListIcon } from "@/components/layout/channel-list-icon";
import {
	MobileQuickViewsStrip,
	type QuickViewStripItem,
} from "@/components/layout/channel-sidebar/mobile-quick-views-strip";
import { useShellChrome } from "@/components/layout/shell-chrome-context";
import { SidebarCategoryContextMenu } from "@/components/layout/channel-sidebar/sidebar-category-context-menu";
import { SidebarCategoryEmptyHint } from "@/components/layout/channel-sidebar/sidebar-category-empty-hint";
import { SidebarCategoryRow } from "@/components/layout/channel-sidebar/sidebar-category-row";
import { SidebarFullRow } from "@/components/layout/channel-sidebar/sidebar-full-row";
import { SidebarStaticCategoryRow } from "@/components/layout/channel-sidebar/sidebar-static-category-row";
import { useIsMobileViewport, useSidebarViewMode } from "@/lib/sidebar-view-mode-storage";
import { SidebarChannelRow } from "@/components/layout/channel-sidebar/sidebar-channel-row";
import { SidebarNavItem } from "@/components/layout/channel-sidebar/sidebar-nav-item";
import {
	SIDEBAR_INSET_X,
	sidebarNestedListClass,
} from "@/components/layout/channel-sidebar/sidebar-nav-styles";
import { sidebarNavGlyphIconClass } from "@/components/layout/sidebar-list-icon";
import { SortableCategoryItem } from "@/features/channel-category/components/sortable-category-item";
import { SortableChannelRow } from "@/features/channel/components/sortable-channel-list";
import { DmSidebarChannelIcon } from "@/features/channel/components/dm-sidebar-channel-icon";
import { formatChannelDisplayName } from "@/features/channel/lib/channel-display";
import { dmPeerDisplayLabel, dmSidebarPeerMember } from "@/features/channel/lib/dm-sidebar-peer";
import { useCategorySettings } from "@/features/channel-category/category-settings/category-settings-provider";
import { useChannelSettings } from "@/features/channel/channel-settings/channel-settings-provider";
import { DeleteChannelConfirmDialog } from "@/features/channel/channel-settings/delete-channel-confirm-dialog";
import { DeleteCategoryConfirmDialog } from "@/features/channel-category/category-settings/delete-category-confirm-dialog";
import { useCreateChannelDialog } from "@/features/channel/create-channel-dialog-provider";
import { useInviteDialog } from "@/features/invite/invite-dialog-provider";
import { translateError } from "@/integrations/i18n/translate-error";
import {
	acquireGatewaySocketChannelActivity,
	setGatewaySocketGroupId,
} from "@/integrations/realtime/gateway-socket";
import { railOrderMove } from "@/features/shell/lib/rail-order";
import { hasGroupPermission } from "@/lib/group-permissions";
import {
	CHANNEL_SIDEBAR_MIN_WIDTH,
	useResizableSidebarWidth,
} from "@/hooks/use-resizable-sidebar-width";
import { channelPath, type QuickViewId } from "@/lib/app-routes";
import { cn } from "@/lib/utils";
import {
	useCreateGroupChannelMutation,
	useDeleteGroupChannelMutation,
	useReorderGroupChannelsMutation,
} from "@/services/channel/channel.mutation";
import {
	useDeleteGroupCategoryMutation,
	useReorderGroupCategoriesMutation,
} from "@/services/channel-category/channel-category.mutation";
import * as channelQuery from "@/services/channel/channel.query";
import { sessionQueryOpts } from "@/services/auth/auth.query";
import { myGroupsQueryOpts } from "@/services/group/group.query";
import { Q_INVITE_MEMBERS } from "@/services/invite/invite.query";
import { listGroupMembers } from "@/services/invite/invite.service";
import type { GroupMember } from "@wichat/contracts/group/member";
import { prefetchChannelMessages } from "@/services/message/prefetch-channel-messages";

function UnreadGlassesIcon({
	className,
	strokeWidth = 1.85,
	"aria-hidden": ariaHidden,
}: {
	className?: string;
	strokeWidth?: number;
	"aria-hidden"?: boolean;
}) {
	return (
		<svg
			viewBox="0 0 24 24"
			fill="none"
			stroke="currentColor"
			strokeWidth={strokeWidth}
			strokeLinecap="round"
			strokeLinejoin="round"
			className={className}
			aria-hidden={ariaHidden}
		>
			<circle cx="6.5" cy="14" r="3.5" />
			<circle cx="17.5" cy="14" r="3.5" />
			<path d="M10 14a2 2 0 0 1 4 0" />
			<path d="M3 14L4.8 7.5A2 2 0 0 1 6.7 6H8" />
			<path d="M21 14l-1.8-6.5A2 2 0 0 0 17.3 6H16" />
			<path d="M3 3l18 18" />
		</svg>
	);
}

type ProductionChannelSidebarProps = {
	groupId: string;
	activeChannelId: string;
	activeQuickView?: QuickViewId;
	width?: number;
	panelResizeHandle?: boolean;
};

export function ProductionChannelSidebar({
	groupId,
	activeChannelId,
	activeQuickView,
	width: controlledWidth,
	panelResizeHandle = false,
}: ProductionChannelSidebarProps) {
	const queryClient = useQueryClient();
	const { t } = useTranslation();
	const router = useRouter();

	useEffect(() => {
		setGatewaySocketGroupId(groupId);
		return acquireGatewaySocketChannelActivity((event) => {
			if (event.group_id !== groupId) return;
			queryClient.setQueryData<ChannelsList>(
				channelQuery.groupChannelsQueryOpts(groupId).queryKey,
				(prev) => {
					if (!prev) return prev;
					const idx = prev.channels.findIndex((c) => c.id === event.channel_id);
					if (idx === -1) return prev;
					const nextChannels = prev.channels.slice();
					nextChannels[idx] = {
						...nextChannels[idx],
						last_message: event.last_message,
					};
					return { ...prev, channels: nextChannels };
				},
			);
		});
	}, [groupId, queryClient]);
	const { navigateToChannel: rawNavigateToChannel, navigateToQuickView: rawNavigateToQuickView } =
		useChannelNavigation();
	const { setMobilePane } = useShellChrome();
	const navigateToChannel = useCallback(
		(targetGroupId: string, targetChannelId: string) => {
			if (typeof window !== "undefined") {
				const isMobile = window.matchMedia("(max-width: 767px)").matches;
				const targetPath = `/channel/${encodeURIComponent(targetGroupId)}/${encodeURIComponent(targetChannelId)}`;
				if (isMobile && window.location.pathname === targetPath) {
					window.history.pushState({ wichatMobileDetail: true }, "", window.location.href);
				}
			}
			setMobilePane("detail");
			rawNavigateToChannel(targetGroupId, targetChannelId);
		},
		[rawNavigateToChannel, setMobilePane],
	);
	const navigateToQuickView = useCallback(
		(targetGroupId: string, targetQuickView: QuickViewId) => {
			setMobilePane("detail");
			rawNavigateToQuickView(targetGroupId, targetQuickView);
		},
		[rawNavigateToQuickView, setMobilePane],
	);
	const { openCreateChannel } = useCreateChannelDialog();
	const { openCategorySettings } = useCategorySettings();
	const { openChannelSettings } = useChannelSettings();
	const { openInvite } = useInviteDialog();
	const createChannel = useCreateGroupChannelMutation(groupId);
	const deleteChannelMutation = useDeleteGroupChannelMutation(groupId);
	const deleteCategoryMutation = useDeleteGroupCategoryMutation(groupId);
	const [pendingDeleteChannel, setPendingDeleteChannel] = useState<{
		id: string;
		name: string;
	} | null>(null);
	const [pendingDeleteCategory, setPendingDeleteCategory] = useState<{
		id: string;
		name: string;
	} | null>(null);
	const channels = useQuery(channelQuery.groupChannelsQueryOpts(groupId));
	const mentionsUnread = useQuery(groupMentionsUnreadCountQueryOpts(groupId));
	const { data: sessionUser } = useQuery(sessionQueryOpts());
	const dmMembersQuery = useQuery({
		queryKey: [Q_INVITE_MEMBERS, groupId, "sidebar-dm"],
		queryFn: () => listGroupMembers(groupId, { limit: 200 }),
		staleTime: 30_000,
		enabled: Boolean(groupId),
	});
	const { data: myGroups = [] } = useQuery(myGroupsQueryOpts());
	const currentGroup = myGroups.find((g) => g.id === groupId);
	const isGroupOwner = currentGroup?.role === "owner";
	const canManageChannels = isGroupOwner || hasGroupPermission(currentGroup, "manage_channels");

	const embeddedInPanel = controlledWidth !== undefined;
	const { width: internalWidth } = useResizableSidebarWidth(!embeddedInPanel);
	const width = controlledWidth ?? internalWidth;

	const [quickViewsOpen, setQuickViewsOpen] = useState(true);
	const [collapsedCategories, setCollapsedCategories] = useState<Record<string, boolean>>({});
	const [chatsOpen, setChatsOpen] = useState(true);
	const [activeMenuId, setActiveMenuId] = useState<string | null>(null);
	const [mobileListOrder, setMobileListOrder] = useState<"recent" | "sections">("recent");
	const { effectiveMode: sidebarViewMode } = useSidebarViewMode();
	const isMobileViewport = useIsMobileViewport();
	const isRecentMobile = isMobileViewport && mobileListOrder === "recent";

	const channelList = channels.data?.channels ?? [];
	const categories = channels.data?.categories ?? [];

	type ActiveDragItem =
		| { type: "category"; categoryId: string; name: string; open: boolean }
		| { type: "channel"; channel: Channel };

	const [activeDrag, setActiveDrag] = useState<ActiveDragItem | null>(null);
	const [dragChannels, setDragChannels] = useState<Channel[] | null>(null);
	const displayedChannels = dragChannels ?? channelList;
	const isChatsSidebarChannel = (c: Channel) => c.type === "dm" || c.sidebar_section === "chats";
	const uncategorizedChannels = displayedChannels.filter(
		(c) => !c.category_id && !isChatsSidebarChannel(c),
	);
	const dmChannels = displayedChannels.filter(isChatsSidebarChannel);

	const dmMembersById = useMemo(() => {
		const map = new Map<string, GroupMember>();
		for (const member of dmMembersQuery.data?.members ?? []) {
			map.set(member.user_id, member);
		}
		return map;
	}, [dmMembersQuery.data?.members]);

	const prefetchChannel = useCallback(
		(channelId: string) => {
			prefetchChannelMessages(queryClient, groupId, channelId);
		},
		[groupId, queryClient],
	);

	const prefetchChannelIntent = useCallback(
		(channelId: string) => {
			prefetchChannelMessages(queryClient, groupId, channelId, { priority: true });
		},
		[groupId, queryClient],
	);

	const reorderCategories = useReorderGroupCategoriesMutation(groupId);
	const reorderChannels = useReorderGroupChannelsMutation(groupId);
	const collapseAllCategories = () => {
		setQuickViewsOpen(false);
		setChatsOpen(false);
		setCollapsedCategories(Object.fromEntries(categories.map((entry) => [entry.id, true])));
	};
	const moveChannelToCategory = (ch: Channel, targetCategoryId: string | null) => {
		const targetIds = channelList
			.filter((entry) => (entry.category_id || null) === targetCategoryId && entry.id !== ch.id)
			.map((entry) => entry.id);
		targetIds.push(ch.id);
		reorderChannels.mutate(
			{
				channelIds: targetIds,
				categoryId: targetCategoryId ?? undefined,
				sidebarSection: "channels",
			},
			{
				onSuccess: () => toast.success(t("channel.channel_context_menu.move_success")),
				onError: (err) => toast.error(translateError(t, err)),
			},
		);
	};
	const duplicateChannel = (ch: Channel) => {
		const parsedKind = creatableChannelKindSchema.safeParse(ch.type);
		createChannel.mutate(
			{
				name: `${ch.name}-copy`.slice(0, 64),
				type: parsedKind.success ? parsedKind.data : "text_only",
				category_id: ch.category_id ?? undefined,
				is_private: ch.is_private,
			},
			{
				onSuccess: () => toast.success(t("channel.channel_context_menu.duplicate_success")),
				onError: (err) => toast.error(translateError(t, err)),
			},
		);
	};
	const moveChannelInCategory = (ch: Channel, edge: "first" | "last") => {
		const catId = ch.category_id || null;
		const siblingIds = channelList
			.filter((entry) => (entry.category_id || null) === catId)
			.map((entry) => entry.id);
		const nextIds = railOrderMove(siblingIds, ch.id, edge);
		if (nextIds.every((id, i) => id === siblingIds[i])) {
			return;
		}
		reorderChannels.mutate(
			{
				channelIds: nextIds,
				categoryId: catId ?? undefined,
				sidebarSection: "channels",
			},
			{
				onError: (err) => toast.error(translateError(t, err)),
			},
		);
	};
	const renderChannelRow = (
		ch: Channel,
		index: number,
		siblingCount: number,
		categoryId?: string,
	) => (
		<SortableChannelRow
			key={ch.id}
			channel={ch}
			viewMode={sidebarViewMode}
			selfUserId={sessionUser?.id}
			categories={categories}
			categoryId={categoryId}
			selected={!activeQuickView && ch.id === activeChannelId}
			disabled={!canManageChannels}
			canManage={canManageChannels}
			isFirstInCategory={index === 0}
			isLastInCategory={index >= siblingCount - 1}
			activeMenuId={activeMenuId}
			onActiveMenuIdChange={setActiveMenuId}
			onSelect={() => navigateToChannel(groupId, ch.id)}
			onPrefetch={() => prefetchChannel(ch.id)}
			onPrefetchIntent={() => prefetchChannelIntent(ch.id)}
			onInvite={() =>
				openInvite({
					scope: "channel",
					groupId,
					groupName: currentGroup?.name ?? "",
					channelId: ch.id,
					channelName: ch.name,
				})
			}
			onMoveToCategory={(targetCategoryId) => moveChannelToCategory(ch, targetCategoryId)}
			onMoveToFirstInCategory={() => moveChannelInCategory(ch, "first")}
			onMoveToLastInCategory={() => moveChannelInCategory(ch, "last")}
			onEditChannel={() =>
				openChannelSettings({
					groupId,
					channelId: ch.id,
					channelName: ch.name,
					channelType: ch.type,
				})
			}
			onDuplicateChannel={() => duplicateChannel(ch)}
			onCreateChannel={() =>
				openCreateChannel({
					groupId,
					groupName: currentGroup?.name,
					defaultCategoryId: ch.category_id ?? undefined,
				})
			}
			onDeleteChannel={() => setPendingDeleteChannel({ id: ch.id, name: ch.name })}
		/>
	);
	const sensors = useSensors(
		useSensor(PointerSensor, { activationConstraint: { distance: 8 } }),
		useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
	);
	const orderedCategoryIds = categories.map((cat) => cat.id);

	const onDragStart = (event: DragStartEvent) => {
		const data = event.active.data.current as
			| { type?: "category"; categoryId?: string }
			| { type?: "channel"; channelId?: string }
			| undefined;
		if (data?.type === "category") {
			const cat = categories.find((c) => c.id === data.categoryId);
			if (cat) {
				setActiveDrag({
					type: "category",
					categoryId: cat.id,
					name: cat.name,
					open: !collapsedCategories[cat.id],
				});
			}
			return;
		}
		if (data?.type === "channel") {
			const ch = channelList.find((c) => c.id === data.channelId);
			if (ch) {
				setActiveDrag({ type: "channel", channel: ch });
				setDragChannels(channelList);
			}
		}
	};

	const onDragOver = (event: DragOverEvent) => {
		if (activeDrag?.type !== "channel") {
			return;
		}
		const { active, over } = event;
		if (!over || active.id === over.id) {
			return;
		}
		const overData = over.data.current as
			{ type?: "category" | "channel"; categoryId?: string } | undefined;
		const targetCategoryId = overData?.categoryId;
		if (!targetCategoryId) {
			return;
		}

		const activeId = String(active.id);
		const overId = String(over.id);

		setDragChannels((prev) => {
			if (!prev) {
				return prev;
			}
			const activeIndex = prev.findIndex((c) => c.id === activeId);
			if (activeIndex < 0) {
				return prev;
			}
			const activeChannel = prev[activeIndex];
			const currentBucket = activeChannel.category_id ?? "";
			if (currentBucket === targetCategoryId) {
				return prev;
			}

			const updated: Channel = {
				...activeChannel,
				sidebar_section: "channels",
				category_id: targetCategoryId,
			};
			const withoutActive = prev.filter((c) => c.id !== activeId);

			if (overData?.type === "channel") {
				const overIndex = withoutActive.findIndex((c) => c.id === overId);
				if (overIndex >= 0) {
					const next = [...withoutActive];
					next.splice(overIndex, 0, updated);
					return next;
				}
			}

			return [...withoutActive, updated];
		});
	};

	const resetDragState = () => {
		setActiveDrag(null);
		setDragChannels(null);
	};

	const collisionDetection: CollisionDetection = (args) => {
		const activeType = args.active.data.current?.type as "category" | "channel" | undefined;

		if (activeType === "category") {
			const categoryContainers = args.droppableContainers.filter(
				(container) =>
					container.data.current?.type === "category" ||
					container.data.current?.type === "favorites",
			);
			const pointerCollisions = pointerWithin({
				...args,
				droppableContainers: categoryContainers,
			});
			if (pointerCollisions.length > 0) {
				return pointerCollisions;
			}
			return closestCenter({
				...args,
				droppableContainers: categoryContainers,
			});
		}

		if (activeType === "channel") {
			const channelContainers = args.droppableContainers.filter(
				(container) => container.data.current?.type === "channel",
			);
			const pointerChannelCollisions = pointerWithin({
				...args,
				droppableContainers: channelContainers,
			});
			if (pointerChannelCollisions.length > 0) {
				return pointerChannelCollisions;
			}

			const categoryContainers = args.droppableContainers.filter(
				(container) =>
					container.data.current?.type === "category" ||
					container.data.current?.type === "favorites",
			);
			const pointerCategoryCollisions = pointerWithin({
				...args,
				droppableContainers: categoryContainers,
			});
			if (pointerCategoryCollisions.length > 0) {
				return pointerCategoryCollisions;
			}

			return closestCenter({
				...args,
				droppableContainers: channelContainers,
			});
		}

		return closestCenter(args);
	};

	const onDragEnd = (event: DragEndEvent) => {
		const { active, over } = event;
		const currentDrag = activeDrag;
		const snapshotChannels = dragChannels ?? channelList;
		resetDragState();

		if (!over) {
			return;
		}

		if (currentDrag?.type === "category") {
			const overData = over.data.current as { categoryId?: string } | undefined;
			const overCategoryId = overData?.categoryId ?? String(over.id);
			if (active.id === overCategoryId) {
				return;
			}
			const oldIndex = categories.findIndex((c) => c.id === active.id);
			const newIndex = categories.findIndex((c) => c.id === overCategoryId);
			if (oldIndex < 0 || newIndex < 0) {
				return;
			}
			const reordered = arrayMove(categories, oldIndex, newIndex);
			reorderCategories.mutate(reordered.map((c) => c.id));
			return;
		}

		if (currentDrag?.type === "channel") {
			const activeId = String(active.id);
			const movedChannel = snapshotChannels.find((c) => c.id === activeId);
			if (!movedChannel) {
				return;
			}
			const targetCategoryId = movedChannel.category_id ?? "";
			const targetChannels = snapshotChannels.filter(
				(c) => (c.category_id ?? "") === targetCategoryId,
			);
			const oldIndex = targetChannels.findIndex((c) => c.id === activeId);
			const overIndex = targetChannels.findIndex((c) => c.id === String(over.id));
			const reordered =
				oldIndex >= 0 && overIndex >= 0 && oldIndex !== overIndex
					? arrayMove(targetChannels, oldIndex, overIndex)
					: targetChannels;

			reorderChannels.mutate({
				channelIds: reordered.map((c) => c.id),
				categoryId: targetCategoryId || undefined,
				sidebarSection: "channels",
			});
		}
	};

	const moveCategory = (categoryId: string, where: "first" | "last") => {
		const next = railOrderMove(orderedCategoryIds, categoryId, where);
		if (next.join() === orderedCategoryIds.join()) {
			return;
		}
		reorderCategories.mutate(next);
	};

	const quickViewItems: QuickViewStripItem[] = [
		{
			id: "mentions",
			menuId: "qv-mentions",
			label: t("shell.sidebar.mentions"),
			icon: AtSign,
			selected: activeQuickView === "mentions",
			badgeCount: mentionsUnread.data?.count,
			onSelect: () => navigateToQuickView(groupId, "mentions"),
		},
		{
			id: "discover",
			menuId: "qv-discover",
			label: t("shell.sidebar.discover"),
			icon: Compass,
			selected: activeQuickView === "discover",
			onSelect: () => navigateToQuickView(groupId, "discover"),
		},
		{
			id: "drafts",
			menuId: "qv-drafts",
			label: t("shell.sidebar.drafts"),
			icon: FileText,
			selected: activeQuickView === "drafts",
			onSelect: () => navigateToQuickView(groupId, "drafts"),
		},
		...(isGroupOwner
			? [
					{
						id: "members",
						menuId: "qv-members",
						label: t("shell.sidebar.members"),
						icon: Users,
						selected: activeQuickView === "members",
						onSelect: () => navigateToQuickView(groupId, "members"),
					},
				]
			: []),
	];

	const recentSortedChannels = useMemo(() => {
		return [...displayedChannels].sort((a, b) => {
			const ta = a.last_message?.created_at ? Date.parse(a.last_message.created_at) : 0;
			const tb = b.last_message?.created_at ? Date.parse(b.last_message.created_at) : 0;
			return tb - ta;
		});
	}, [displayedChannels]);

	const mobileQuickViewItems: QuickViewStripItem[] = [
		{
			id: "unread",
			menuId: "qv-unread",
			label: "Unread",
			icon: UnreadGlassesIcon,
			onSelect: () => toast.info("Unread — coming soon"),
		},
		...quickViewItems.slice(0, 1),
		{
			id: "updates",
			menuId: "qv-updates",
			label: "Updates",
			icon: CircleDashed,
			onSelect: () => toast.info("Updates — coming soon"),
		},
		{
			id: "list-order",
			menuId: "qv-list-order",
			label: mobileListOrder === "recent" ? "Sections" : "Recent",
			icon: mobileListOrder === "recent" ? LayoutGrid : Clock,
			onSelect: () => setMobileListOrder((prev) => (prev === "recent" ? "sections" : "recent")),
		},
		...quickViewItems.slice(1),
	];

	return (
		<div
			className={cn(
				"relative flex h-full flex-col border-r border-sidebar-border bg-sidebar text-sidebar-foreground",
				embeddedInPanel ? "min-w-0 w-full" : "shrink-0",
			)}
			style={embeddedInPanel ? undefined : { width }}
		>
			<div className="flex min-h-0 flex-1 flex-col pt-1">
				<div className="thin-scroll flex-1 overflow-y-auto pb-[calc(4.75rem+env(safe-area-inset-bottom))] md:pb-20">
					<MobileQuickViewsStrip items={mobileQuickViewItems} />
					<div className={SIDEBAR_INSET_X}>
						<div className="group/cat hidden md:block">
							<SidebarCategoryContextMenu
								categoryName={t("shell.sidebar.quick_views")}
								open={quickViewsOpen}
								onToggle={() => setQuickViewsOpen((o) => !o)}
								onCollapseAll={collapseAllCategories}
							>
								<SidebarCategoryRow
									title={t("shell.sidebar.quick_views")}
									open={quickViewsOpen}
									onToggle={() => setQuickViewsOpen((o) => !o)}
									menuId="cat-quick-views"
									activeMenuId={activeMenuId}
									onActiveMenuIdChange={setActiveMenuId}
								/>
							</SidebarCategoryContextMenu>
							{quickViewsOpen ? (
								<nav className={sidebarNestedListClass}>
									{quickViewItems.map((item) => {
										const Icon = item.icon;
										return (
											<SidebarNavItem
												key={item.id}
												menuId={item.menuId}
												activeMenuId={activeMenuId}
												onActiveMenuIdChange={setActiveMenuId}
												selected={item.selected}
												onSelect={item.onSelect}
												icon={<Icon className={sidebarNavGlyphIconClass} strokeWidth={2} />}
												label={item.label}
												badgeCount={item.badgeCount}
											/>
										);
									})}
								</nav>
							) : null}
						</div>
						{isRecentMobile ? (
							<div className="mt-1">
								<SidebarStaticCategoryRow title="Recent" />
								<ul className="flex flex-col gap-0">
									{recentSortedChannels.map((ch) => {
										const isDm = isChatsSidebarChannel(ch);
										const peer = isDm
											? (dmMembersById.get(ch.dm_peer_user_id ?? "") ??
												dmSidebarPeerMember(ch, dmMembersQuery.data?.members, sessionUser?.id))
											: undefined;
										const label = isDm
											? dmPeerDisplayLabel(ch.name, peer)
											: formatChannelDisplayName(ch.name);
										const selected = !activeQuickView && ch.id === activeChannelId;
										const icon = isDm ? (
											<DmSidebarChannelIcon
												channel={ch}
												peer={peer}
												size={sidebarViewMode === "full" ? "md" : "xs"}
												className={sidebarViewMode === "full" ? "size-10 md:size-9" : undefined}
											/>
										) : (
											<ChannelListIcon
												type={ch.type}
												channelName={ch.name}
												imageUrl={ch.image_url}
												variant={sidebarViewMode === "full" ? "header" : "list"}
											/>
										);
										return sidebarViewMode === "full" ? (
											<SidebarFullRow
												key={ch.id}
												menuId={`recent-${ch.id}`}
												activeMenuId={activeMenuId}
												onActiveMenuIdChange={setActiveMenuId}
												isDm={isDm}
												icon={icon}
												label={label}
												lastMessage={ch.last_message}
												selfUserId={sessionUser?.id}
												selected={selected}
												onSelect={() => navigateToChannel(groupId, ch.id)}
												onPrefetch={() => prefetchChannel(ch.id)}
												onPrefetchIntent={() => prefetchChannelIntent(ch.id)}
											/>
										) : (
											<SidebarChannelRow
												key={ch.id}
												menuId={`recent-${ch.id}`}
												activeMenuId={activeMenuId}
												onActiveMenuIdChange={setActiveMenuId}
												icon={icon}
												label={label}
												selected={selected}
												unread={(ch.unread_count ?? 0) > 0 && !selected}
												onSelect={() => navigateToChannel(groupId, ch.id)}
												onPrefetch={() => prefetchChannel(ch.id)}
												onPrefetchIntent={() => prefetchChannelIntent(ch.id)}
											/>
										);
									})}
								</ul>
							</div>
						) : (
							<>
								<DndContext
									sensors={sensors}
									collisionDetection={collisionDetection}
									onDragStart={onDragStart}
									onDragOver={onDragOver}
									onDragEnd={onDragEnd}
									onDragCancel={resetDragState}
								>
									{uncategorizedChannels.length > 0 ? (
										<SortableContext
											items={uncategorizedChannels.map((ch) => ch.id)}
											strategy={verticalListSortingStrategy}
										>
											<div className={cn(sidebarNestedListClass, "mt-2")}>
												{uncategorizedChannels.map((ch, idx) =>
													renderChannelRow(ch, idx, uncategorizedChannels.length, ""),
												)}
											</div>
										</SortableContext>
									) : null}
									<SortableContext
										items={orderedCategoryIds}
										strategy={verticalListSortingStrategy}
									>
										{categories.map((cat, index) => {
											const isOpen = !collapsedCategories[cat.id];
											const catChannels = displayedChannels.filter(
												(ch) => ch.category_id === cat.id && !isChatsSidebarChannel(ch),
											);
											const toggleCategory = () =>
												setCollapsedCategories((prev) => ({
													...prev,
													[cat.id]: isOpen,
												}));
											return (
												<SortableCategoryItem
													key={cat.id}
													categoryId={cat.id}
													categoryName={cat.name}
													open={isOpen}
													canManage={canManageChannels}
													isFirst={index === 0}
													isLast={index === categories.length - 1}
													addLabel={t("channel_category.context_menu.create_channel")}
													onToggle={toggleCategory}
													onCollapseAll={collapseAllCategories}
													onAddClick={
														canManageChannels
															? () =>
																	openCreateChannel({
																		groupId,
																		groupName: currentGroup?.name,
																		defaultCategoryId: cat.id,
																	})
															: undefined
													}
													onMoveToTop={() => moveCategory(cat.id, "first")}
													onMoveToBottom={() => moveCategory(cat.id, "last")}
													onEditCategory={
														canManageChannels
															? () =>
																	openCategorySettings({
																		groupId,
																		categoryId: cat.id,
																		categoryName: cat.name,
																		isPrivate: cat.is_private,
																	})
															: undefined
													}
													onDeleteCategory={
														canManageChannels
															? () => setPendingDeleteCategory({ id: cat.id, name: cat.name })
															: undefined
													}
												>
													{isOpen ? (
														catChannels.length > 0 ? (
															<SortableContext
																items={catChannels.map((ch) => ch.id)}
																strategy={verticalListSortingStrategy}
															>
																<div className={sidebarNestedListClass}>
																	{catChannels.map((ch, idx) =>
																		renderChannelRow(ch, idx, catChannels.length, cat.id),
																	)}
																</div>
															</SortableContext>
														) : channels.isPending ? null : (
															<SidebarCategoryEmptyHint>
																{t("shell.sidebar.empty_channels")}
															</SidebarCategoryEmptyHint>
														)
													) : null}
												</SortableCategoryItem>
											);
										})}
									</SortableContext>
									<DragOverlay dropAnimation={null}>
										{activeDrag?.type === "category" ? (
											<div className="rounded-md bg-sidebar/95 shadow-md ring-1 ring-border">
												<SidebarCategoryRow
													title={activeDrag.name}
													open={activeDrag.open}
													onToggle={() => {}}
												/>
											</div>
										) : activeDrag?.type === "channel" ? (
											<div className="rounded-md bg-sidebar/95 shadow-md ring-1 ring-border">
												<SidebarChannelRow
													menuId={`drag-${activeDrag.channel.id}`}
													activeMenuId={null}
													onActiveMenuIdChange={() => {}}
													icon={
														<ChannelListIcon
															type={activeDrag.channel.type}
															channelName={activeDrag.channel.name}
															imageUrl={activeDrag.channel.image_url}
														/>
													}
													label={formatChannelDisplayName(activeDrag.channel.name)}
													selected={!activeQuickView && activeDrag.channel.id === activeChannelId}
													onSelect={() => {}}
												/>
											</div>
										) : null}
									</DragOverlay>
								</DndContext>
								<div className="group/cat mt-2">
									<SidebarCategoryContextMenu
										categoryName={t("shell.sidebar.chats")}
										open={chatsOpen}
										onToggle={() => setChatsOpen((o) => !o)}
										onCollapseAll={collapseAllCategories}
									>
										<SidebarCategoryRow
											title={t("shell.sidebar.chats")}
											open={chatsOpen}
											onToggle={() => setChatsOpen((o) => !o)}
											onAddClick={() => toast.info(t("shell.sidebar.chats"))}
											addLabel={t("shell.sidebar.chats")}
										/>
									</SidebarCategoryContextMenu>
									{chatsOpen ? (
										dmChannels.length === 0 ? (
											<SidebarCategoryEmptyHint>
												{t("shell.sidebar.empty_chats")}
											</SidebarCategoryEmptyHint>
										) : (
											<ul className={sidebarNestedListClass}>
												{dmChannels.map((ch) => {
													const peer =
														dmMembersById.get(ch.dm_peer_user_id ?? "") ??
														dmSidebarPeerMember(ch, dmMembersQuery.data?.members, sessionUser?.id);
													return sidebarViewMode === "full" ? (
														<SidebarFullRow
															key={ch.id}
															menuId={`dm-${ch.id}`}
															activeMenuId={activeMenuId}
															onActiveMenuIdChange={setActiveMenuId}
															isDm
															icon={
																<DmSidebarChannelIcon
																	channel={ch}
																	peer={peer}
																	size="md"
																	className="size-10 md:size-9"
																/>
															}
															label={dmPeerDisplayLabel(ch.name, peer)}
															lastMessage={ch.last_message}
															selfUserId={sessionUser?.id}
															selected={!activeQuickView && ch.id === activeChannelId}
															onSelect={() => navigateToChannel(groupId, ch.id)}
															onPrefetch={() => prefetchChannel(ch.id)}
															onPrefetchIntent={() => prefetchChannelIntent(ch.id)}
														/>
													) : (
														<SidebarChannelRow
															key={ch.id}
															menuId={`dm-${ch.id}`}
															activeMenuId={activeMenuId}
															onActiveMenuIdChange={setActiveMenuId}
															icon={<DmSidebarChannelIcon channel={ch} peer={peer} />}
															label={dmPeerDisplayLabel(ch.name, peer)}
															selected={!activeQuickView && ch.id === activeChannelId}
															unread={
																(ch.unread_count ?? 0) > 0 &&
																!(!activeQuickView && ch.id === activeChannelId)
															}
															onSelect={() => navigateToChannel(groupId, ch.id)}
															onPrefetch={() => prefetchChannel(ch.id)}
															onPrefetchIntent={() => prefetchChannelIntent(ch.id)}
														/>
													);
												})}
											</ul>
										)
									) : null}
								</div>
							</>
						)}
					</div>
				</div>
			</div>
			{!panelResizeHandle ? null : (
				<div className="pointer-events-none absolute inset-y-0 right-0 w-px" aria-hidden />
			)}
			<DeleteChannelConfirmDialog
				channelName={pendingDeleteChannel?.name ?? ""}
				open={pendingDeleteChannel !== null}
				onOpenChange={(open) => {
					if (!open) {
						setPendingDeleteChannel(null);
					}
				}}
				confirmDisabled={deleteChannelMutation.isPending}
				onConfirm={() => {
					if (!pendingDeleteChannel) {
						return;
					}
					const targetChannel = pendingDeleteChannel;
					deleteChannelMutation.mutate(targetChannel.id, {
						onSuccess: () => {
							setPendingDeleteChannel(null);
							toast.success(
								t("channel.channel_settings.deleted_toast", { name: targetChannel.name }),
							);
							if (targetChannel.id === activeChannelId) {
								const nextChannel = channels.data?.channels.find((c) => c.id !== targetChannel.id);
								router.replace(
									nextChannel
										? channelPath(groupId, nextChannel.id)
										: `/channel/${encodeURIComponent(groupId)}`,
								);
							}
						},
						onError: (err) => {
							toast.error(translateError(t, err));
						},
					});
				}}
			/>
			<DeleteCategoryConfirmDialog
				categoryName={pendingDeleteCategory?.name ?? ""}
				open={pendingDeleteCategory !== null}
				onOpenChange={(open) => {
					if (!open) {
						setPendingDeleteCategory(null);
					}
				}}
				confirmDisabled={deleteCategoryMutation.isPending}
				onConfirm={() => {
					if (!pendingDeleteCategory) {
						return;
					}
					const targetCat = pendingDeleteCategory;
					deleteCategoryMutation.mutate(targetCat.id, {
						onSuccess: () => {
							setPendingDeleteCategory(null);
							toast.success(t("channel_category.settings.deleted_toast", { name: targetCat.name }));
						},
						onError: (err) => {
							toast.error(translateError(t, err));
						},
					});
				}}
			/>
		</div>
	);
}

export { CHANNEL_SIDEBAR_MIN_WIDTH };
