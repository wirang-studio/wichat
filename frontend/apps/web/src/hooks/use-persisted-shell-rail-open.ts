"use client";

import { useCallback, useEffect, useState } from "react";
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
 * - Mobile (`< md`): starts closed and auto-closes on viewport transition into mobile so the overlay drawer does not cover the viewport.
 */
export function usePersistedShellRailOpen() {
	const [railOpen, setRailOpenState] = useState(readInitialRailOpen);
	const [suppressMotion, setSuppressMotion] = useState(false);

	useEffect(() => {
		const mql = window.matchMedia(MOBILE_RAIL_MEDIA_QUERY);
		const handleChange = (event: MediaQueryListEvent) => {
			setSuppressMotion(true);
			setRailOpenState(event.matches ? false : readShellRailOpen());
		};
		mql.addEventListener("change", handleChange);
		return () => mql.removeEventListener("change", handleChange);
	}, []);

	useEffect(() => {
		if (!suppressMotion) return;
		const frame = requestAnimationFrame(() => setSuppressMotion(false));
		return () => cancelAnimationFrame(frame);
	}, [suppressMotion]);

	const setRailOpen = useCallback((next: boolean | ((prev: boolean) => boolean)) => {
		setSuppressMotion(false);
		setRailOpenState((prev) => {
			const value = typeof next === "function" ? next(prev) : next;
			if (!window.matchMedia(MOBILE_RAIL_MEDIA_QUERY).matches) {
				writeShellRailOpen(value);
			}
			return value;
		});
	}, []);

	return [railOpen, setRailOpen, suppressMotion] as const;
}
