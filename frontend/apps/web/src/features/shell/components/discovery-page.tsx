"use client";

import { Compass, Plus } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useGroupOnboarding } from "@/features/group/group-onboarding-provider";

export function DiscoveryPage() {
	const { t } = useTranslation();
	const { openOnboarding } = useGroupOnboarding();

	return (
		<div className="flex h-full min-h-0 flex-1 flex-col items-center justify-center px-6 py-12 text-center">
			<div className="flex max-w-md flex-col items-center gap-3">
				<div className="flex size-12 items-center justify-center rounded-2xl border border-border bg-card text-foreground shadow-sm">
					<Compass className="size-6" strokeWidth={1.75} aria-hidden />
				</div>
				<h1 className="text-xl font-semibold tracking-tight text-foreground">
					{t("shell.discovery_page.title")}
				</h1>
				<p className="text-sm leading-relaxed text-muted-foreground">
					{t("shell.discovery_page.description")}
				</p>
				<Button type="button" className="mt-2 gap-1.5" onClick={() => openOnboarding("pick")}>
					<Plus className="size-4" aria-hidden />
					<span>{t("shell.add_group")}</span>
				</Button>
			</div>
		</div>
	);
}
