"use client";

import { useSyncExternalStore } from "react";

export type SidebarViewModePreference = "auto" | "compact" | "full";
export type ResolvedSidebarViewMode = "compact" | "full";

const STORAGE_KEY = "wichat:sidebar-view-mode";
const CHANGE_EVENT = "wichat:sidebar-view-mode-change";
const MOBILE_MEDIA_QUERY = "(max-width: 767px)";

export function readSidebarViewModePreference(): SidebarViewModePreference {
	if (typeof window === "undefined") {
		return "auto";
	}
	try {
		const raw = window.localStorage.getItem(STORAGE_KEY);
		if (raw === "compact" || raw === "full" || raw === "auto") {
			return raw;
		}
	} catch {
		/* storage unavailable */
	}
	return "auto";
}

export function writeSidebarViewModePreference(mode: SidebarViewModePreference): void {
	if (typeof window === "undefined") {
		return;
	}
	try {
		window.localStorage.setItem(STORAGE_KEY, mode);
	} catch {
		/* storage unavailable */
	}
	window.dispatchEvent(new CustomEvent(CHANGE_EVENT));
}

function subscribePreference(onStoreChange: () => void): () => void {
	if (typeof window === "undefined") {
		return () => {};
	}
	const handler = () => onStoreChange();
	window.addEventListener("storage", handler);
	window.addEventListener(CHANGE_EVENT, handler);
	return () => {
		window.removeEventListener("storage", handler);
		window.removeEventListener(CHANGE_EVENT, handler);
	};
}

function subscribeIsMobile(onStoreChange: () => void): () => void {
	if (typeof window === "undefined") {
		return () => {};
	}
	const mql = window.matchMedia(MOBILE_MEDIA_QUERY);
	mql.addEventListener("change", onStoreChange);
	return () => mql.removeEventListener("change", onStoreChange);
}

function getIsMobileSnapshot(): boolean {
	if (typeof window === "undefined") {
		return false;
	}
	return window.matchMedia(MOBILE_MEDIA_QUERY).matches;
}

export function useIsMobileViewport(): boolean {
	return useSyncExternalStore(subscribeIsMobile, getIsMobileSnapshot, () => false);
}

export function useSidebarViewMode(): {
	preference: SidebarViewModePreference;
	setPreference: (mode: SidebarViewModePreference) => void;
	effectiveMode: ResolvedSidebarViewMode;
} {
	const preference = useSyncExternalStore<SidebarViewModePreference>(
		subscribePreference,
		readSidebarViewModePreference,
		() => "auto",
	);
	const isMobile = useIsMobileViewport();

	const effectiveMode: ResolvedSidebarViewMode =
		preference === "auto" ? (isMobile ? "full" : "compact") : preference;

	return {
		preference,
		setPreference: writeSidebarViewModePreference,
		effectiveMode,
	};
}
