"use client";

import { useCallback, useState } from "react";
import { readShellRailOpen, writeShellRailOpen } from "@/lib/shell-rail-storage";

const MOBILE_RAIL_MEDIA_QUERY = "(max-width: 767px)";

function readInitialRailOpen(): boolean {
	if (typeof window !== "undefined" && window.matchMedia(MOBILE_RAIL_MEDIA_QUERY).matches) {
		return false;
	}
	return readShellRailOpen();
}

/**
 * Shell group rail expanded/collapsed:
 * - Desktop (`>= md`): restored from `localStorage`.
 * - Mobile (`< md`): starts closed so the overlay drawer does not cover the viewport.
 */
export function usePersistedShellRailOpen() {
	const [railOpen, setRailOpenState] = useState(readInitialRailOpen);

	const setRailOpen = useCallback((next: boolean | ((prev: boolean) => boolean)) => {
		setRailOpenState((prev) => {
			const value = typeof next === "function" ? next(prev) : next;
			if (!window.matchMedia(MOBILE_RAIL_MEDIA_QUERY).matches) {
				writeShellRailOpen(value);
			}
			return value;
		});
	}, []);

	return [railOpen, setRailOpen] as const;
}
