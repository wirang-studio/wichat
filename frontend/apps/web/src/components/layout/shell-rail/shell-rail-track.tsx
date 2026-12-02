"use client";

import type { ReactNode } from "react";
import {
	shellRailBackdropClass,
	shellRailColumnClass,
	shellRailTrackClass,
} from "@/components/layout/shell-rail/shell-rail-aside";

type ShellRailTrackProps = {
	open: boolean;
	suppressMotion?: boolean;
	rail: ReactNode;
	children: ReactNode;
	onClose?: () => void;
	className?: string;
};

/**
 * Rail track: mobile renders the rail as a GPU-composited overlay drawer with backdrop;
 * desktop (`md+`) renders a side-by-side column (`w-0` ↔ `--shell-rail-width`).
 */
export function ShellRailTrack({
	open,
	suppressMotion = false,
	rail,
	children,
	onClose,
	className,
}: ShellRailTrackProps) {
	return (
		<div className={shellRailTrackClass(className)}>
			<div
				aria-hidden="true"
				className={shellRailBackdropClass(open, suppressMotion)}
				onClick={onClose}
			/>
			<div className={shellRailColumnClass(open, suppressMotion)}>{rail}</div>
			{children}
		</div>
	);
}
