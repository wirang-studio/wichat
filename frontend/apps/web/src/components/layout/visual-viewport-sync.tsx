"use client";

import { useEffect } from "react";

/**
 * Keeps `--app-viewport-h` synced with `window.visualViewport.height` when a mobile
 * browser (such as iOS Safari) opens the soft keyboard without resizing `100dvh`,
 * preventing sticky headers from scrolling off the top of the screen.
 */
export function VisualViewportSync() {
	useEffect(() => {
		const vv = window.visualViewport;
		if (!vv) {
			return;
		}

		const sync = () => {
			const root = document.documentElement;
			if (vv.height < window.innerHeight - 1) {
				root.style.setProperty("--app-viewport-h", `${Math.round(vv.height)}px`);
				if (window.scrollY !== 0 || vv.offsetTop !== 0) {
					window.scrollTo(0, 0);
				}
			} else {
				root.style.removeProperty("--app-viewport-h");
			}
		};

		sync();
		vv.addEventListener("resize", sync);
		vv.addEventListener("scroll", sync);
		return () => {
			vv.removeEventListener("resize", sync);
			vv.removeEventListener("scroll", sync);
			document.documentElement.style.removeProperty("--app-viewport-h");
		};
	}, []);

	return null;
}
