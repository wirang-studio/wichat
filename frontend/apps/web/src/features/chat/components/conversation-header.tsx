"use client";

import { ArrowLeft, MoreVertical, PanelRight, Phone, Plus, Search, UserPlus } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { ConversationNavIcon } from "@/components/layout/channel-nav-icon";
import {
	ConversationTabActionRow,
	ConversationTabNav,
	ConversationTabRow,
} from "@/components/layout/conversation-tab-row";
import { useOptionalShellChrome } from "@/components/layout/shell-chrome-context";
import {
	WorkspaceHeaderIconButton,
	workspaceHeaderIconClass,
} from "@/components/layout/workspace-header-icon-button";
import { WorkspaceSplitIconControl } from "@/components/layout/workspace-split-icon-control";
import type { ShellNavTarget } from "@/components/layout/shell-navigation";
import { cn } from "@/lib/utils";

const CONVERSATION_TABS = ["Chat", "Pinned", "Shared"] as const;
type ConversationTab = (typeof CONVERSATION_TABS)[number];

function isSelfDm(active: ShellNavTarget) {
	return active.id === "fav-self-dm";
}

type ConversationHeaderProps = {
	active: ShellNavTarget;
	onOpenSidebar?: () => void;
	onBack?: () => void;
	/** `"mobile"` shows back button on `< md`; `"compact"` shows it on `< lg` (e.g. Mentions split view). */
	backVisibility?: "mobile" | "compact";
	/** Desktop paired row draws one divider on the parent; mobile keeps it here. */
	showBottomDivider?: boolean;
};

export function ConversationHeader({
	active,
	onOpenSidebar,
	onBack,
	backVisibility = "mobile",
	showBottomDivider = true,
}: ConversationHeaderProps) {
	const { t } = useTranslation();
	const shellChrome = useOptionalShellChrome();
	const [tab, setTab] = useState<ConversationTab>("Chat");
	const selfDm = isSelfDm(active);
	const membersQuickView = active.kind === "quickView" && active.id === "qv-members";
	const handleBack =
		onBack ??
		onOpenSidebar ??
		(() => {
			if (
				typeof window !== "undefined" &&
				(window.history.state as { wichatMobileDetail?: boolean } | null)?.wichatMobileDetail
			) {
				window.history.back();
				return;
			}
			shellChrome?.setMobilePane("sidebar");
		});

	return (
		<div
			className={cn(
				"flex h-[calc(52px+env(safe-area-inset-top))] min-h-[52px] shrink-0 items-center gap-2 bg-chat-surface px-3 pt-[env(safe-area-inset-top)] md:h-[46px] md:min-h-[46px] md:gap-3 md:px-4 md:pt-0",
				showBottomDivider && "border-b border-black",
			)}
		>
			<button
				type="button"
				className={cn(
					"-ml-1.5 flex size-9 shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-foreground",
					backVisibility === "compact" ? "lg:hidden" : "md:hidden",
				)}
				onClick={handleBack}
				aria-label={t("dialog.back", "Back")}
			>
				<ArrowLeft className="size-5" strokeWidth={1.8} aria-hidden />
			</button>

			<div className="flex min-w-0 shrink-0 items-center gap-2.5 sm:max-w-[min(240px,38%)]">
				<span aria-hidden>
					<ConversationNavIcon active={active} variant="header" />
				</span>
				<span className="truncate text-[17px] font-semibold leading-tight tracking-tight text-sidebar-foreground md:text-base">
					{active.label}
				</span>
			</div>

			{membersQuickView ? null : (
				<ConversationTabNav>
					{CONVERSATION_TABS.map((label) => {
						const selected = tab === label;
						return (
							<ConversationTabRow key={label} selected={selected}>
								<button
									type="button"
									onClick={() => setTab(label)}
									className={cn(
										"shrink-0 text-xs font-medium transition-colors lg:text-[13px]",
										selected
											? "text-sidebar-foreground"
											: "text-muted-foreground hover:text-sidebar-foreground",
									)}
									aria-current={selected ? "page" : undefined}
								>
									{label}
								</button>
							</ConversationTabRow>
						);
					})}
					<ConversationTabActionRow>
						<WorkspaceHeaderIconButton className="shrink-0" aria-label="Add tab">
							<Plus className="size-4" strokeWidth={2} />
						</WorkspaceHeaderIconButton>
					</ConversationTabActionRow>
				</ConversationTabNav>
			)}

			{membersQuickView ? null : (
				<div className="ml-auto flex shrink-0 items-center gap-0.5">
					{!selfDm ? (
						<>
							<div className="hidden lg:flex">
								<WorkspaceSplitIconControl
									mainAriaLabel="Start call"
									optionsAriaLabel="Call options"
								>
									<Phone className={workspaceHeaderIconClass} strokeWidth={2} />
								</WorkspaceSplitIconControl>
							</div>
							<WorkspaceHeaderIconButton className="hidden lg:flex" aria-label="Add people">
								<UserPlus className={workspaceHeaderIconClass} strokeWidth={2} />
							</WorkspaceHeaderIconButton>
						</>
					) : null}
					<WorkspaceHeaderIconButton aria-label="Search in conversation">
						<Search className={workspaceHeaderIconClass} strokeWidth={2} />
					</WorkspaceHeaderIconButton>
					<WorkspaceHeaderIconButton className="hidden lg:flex" aria-label="Open details panel">
						<PanelRight className={workspaceHeaderIconClass} strokeWidth={2} />
					</WorkspaceHeaderIconButton>
					<WorkspaceHeaderIconButton aria-label="More actions">
						<MoreVertical className={workspaceHeaderIconClass} strokeWidth={2} />
					</WorkspaceHeaderIconButton>
				</div>
			)}
		</div>
	);
}
