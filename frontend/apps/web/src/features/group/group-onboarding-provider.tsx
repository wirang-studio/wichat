"use client";

import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from "react";
import {
	GroupOnboardingDialog,
	type GroupOnboardingMode,
} from "@/features/group/group-onboarding-flow";

type GroupOnboardingContextValue = {
	open: boolean;
	openOnboarding: (mode?: GroupOnboardingMode) => void;
	closeOnboarding: () => void;
};

const GroupOnboardingContext = createContext<GroupOnboardingContextValue | null>(null);

export function GroupOnboardingProvider({ children }: { children: ReactNode }) {
	const [open, setOpen] = useState(false);
	const [entryMode, setEntryMode] = useState<GroupOnboardingMode>("pick");

	const openOnboarding = useCallback((mode: GroupOnboardingMode = "pick") => {
		setEntryMode(mode);
		setOpen(true);
	}, []);
	const closeOnboarding = useCallback(() => setOpen(false), []);

	const value = useMemo(
		() => ({ open, openOnboarding, closeOnboarding }),
		[open, openOnboarding, closeOnboarding],
	);

	return (
		<GroupOnboardingContext.Provider value={value}>
			{children}
			<GroupOnboardingDialog open={open} onOpenChange={setOpen} entryMode={entryMode} />
		</GroupOnboardingContext.Provider>
	);
}

export function useGroupOnboarding() {
	const ctx = useContext(GroupOnboardingContext);
	if (!ctx) {
		throw new Error("useGroupOnboarding must be used within GroupOnboardingProvider");
	}
	return ctx;
}
