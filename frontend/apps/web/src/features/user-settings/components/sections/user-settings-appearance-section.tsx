"use client";

import { Check, LayoutList, Rows3, Sparkles } from "lucide-react";
import {
	useSidebarViewMode,
	type SidebarViewModePreference,
} from "@/lib/sidebar-view-mode-storage";
import { cn } from "@/lib/utils";

type ModeOption = {
	id: SidebarViewModePreference;
	title: string;
	description: string;
	icon: typeof Sparkles;
};

const MODE_OPTIONS: readonly ModeOption[] = [
	{
		id: "auto",
		title: "Auto (Recommended)",
		description: "Full preview on mobile, compact list on tablet and desktop.",
		icon: Sparkles,
	},
	{
		id: "compact",
		title: "Compact",
		description: "Single-line channel and DM rows for maximum density.",
		icon: Rows3,
	},
	{
		id: "full",
		title: "Full",
		description: "Two-line rows with channel avatar, timestamp, and last message preview.",
		icon: LayoutList,
	},
];

export function UserSettingsAppearanceSection() {
	const { preference, setPreference } = useSidebarViewMode();

	return (
		<div className="space-y-6">
			<section className="space-y-3">
				<div>
					<h3 className="text-sm font-semibold text-foreground">Sidebar list view</h3>
					<p className="mt-0.5 text-xs text-muted-foreground">
						Choose how channels and direct messages appear in the sidebar.
					</p>
				</div>

				<div className="grid gap-2.5 sm:grid-cols-3">
					{MODE_OPTIONS.map((option) => {
						const Icon = option.icon;
						const selected = preference === option.id;
						return (
							<button
								key={option.id}
								type="button"
								data-testid={`sidebar-view-mode-${option.id}`}
								aria-pressed={selected}
								onClick={() => setPreference(option.id)}
								className={cn(
									"relative flex flex-col items-start gap-2 rounded-xl border p-3.5 text-left transition-colors",
									selected
										? "border-primary bg-primary/5 text-foreground"
										: "border-border bg-card text-foreground hover:bg-muted/50",
								)}
							>
								<div className="flex w-full items-center justify-between gap-2">
									<span className="flex size-8 items-center justify-center rounded-lg bg-muted text-foreground">
										<Icon className="size-4" aria-hidden />
									</span>
									{selected ? (
										<span className="flex size-5 items-center justify-center rounded-full bg-primary text-primary-foreground">
											<Check className="size-3" strokeWidth={2.5} aria-hidden />
										</span>
									) : null}
								</div>
								<div>
									<div className="text-sm font-semibold">{option.title}</div>
									<p className="mt-0.5 text-xs leading-relaxed text-muted-foreground">
										{option.description}
									</p>
								</div>
							</button>
						);
					})}
				</div>
			</section>
		</div>
	);
}
