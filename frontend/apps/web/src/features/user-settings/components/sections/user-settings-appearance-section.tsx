"use client";

import { Check, LayoutList, Rows3 } from "lucide-react";
import {
	useSidebarViewMode,
	type SidebarViewModePreference,
} from "@/lib/sidebar-view-mode-storage";
import { cn } from "@/lib/utils";

type ModeOption = {
	id: SidebarViewModePreference;
	title: string;
	description: string;
	icon: typeof Rows3;
};

const MODE_OPTIONS: readonly ModeOption[] = [
	{
		id: "compact",
		title: "Compact",
		description:
			"Default on tablet and desktop. Single-line channel and DM rows for maximum density.",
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
	const { preference, setPreference, isMobile } = useSidebarViewMode();

	return (
		<div className="space-y-6">
			<section className="space-y-3">
				<div>
					<h3 className="text-sm font-semibold text-foreground">Sidebar list view</h3>
					<p className="mt-0.5 text-xs text-muted-foreground">
						Choose how channels and direct messages appear in the sidebar on tablet and desktop.
						Mobile always uses Full view.
					</p>
				</div>

				{isMobile ? (
					<p className="rounded-lg border border-border bg-muted/40 px-3 py-2 text-xs text-muted-foreground">
						Sidebar list view is locked to <span className="font-medium text-foreground">Full</span>{" "}
						on mobile. Switch to tablet or desktop to customize this setting.
					</p>
				) : null}

				<div className="grid gap-2.5 sm:grid-cols-2">
					{MODE_OPTIONS.map((option) => {
						const Icon = option.icon;
						const selected = isMobile ? option.id === "full" : preference === option.id;
						return (
							<button
								key={option.id}
								type="button"
								disabled={isMobile}
								data-testid={`sidebar-view-mode-${option.id}`}
								aria-pressed={selected}
								onClick={() => setPreference(option.id)}
								className={cn(
									"relative flex flex-col items-start gap-2 rounded-xl border p-3.5 text-left transition-colors",
									isMobile ? "cursor-not-allowed opacity-60" : "",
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
