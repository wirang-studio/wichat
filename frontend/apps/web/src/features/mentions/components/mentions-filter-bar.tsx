"use client";

import { useTranslation } from "react-i18next";
import type { MentionsFilterId } from "@/features/mentions/lib/mentions-filters";
import { cn } from "@/lib/utils";

const FILTER_PILLS: MentionsFilterId[] = ["unread", "channels", "chats"];

type MentionsFilterBarProps = {
	filter: MentionsFilterId;
	onFilterChange: (filter: MentionsFilterId) => void;
	className?: string;
};

/** Filter pills for the Mentions sub-sidebar, rendered below the sub-sidebar header. */
export function MentionsFilterBar({ filter, onFilterChange, className }: MentionsFilterBarProps) {
	const { t } = useTranslation();

	return (
		<div className={cn("flex flex-wrap gap-1.5 border-b border-border px-3 py-2.5", className)}>
			{FILTER_PILLS.map((id) => {
				const selected = filter === id;
				return (
					<button
						key={id}
						type="button"
						aria-pressed={selected}
						onClick={() => onFilterChange(id)}
						className={cn(
							"rounded-full px-3 py-1.5 text-xs font-medium transition md:px-2.5 md:py-1",
							selected
								? "bg-primary text-primary-foreground"
								: "bg-muted text-muted-foreground hover:bg-muted/80",
						)}
					>
						{t(`shell.mentions.filter_${id}`)}
					</button>
				);
			})}
		</div>
	);
}
