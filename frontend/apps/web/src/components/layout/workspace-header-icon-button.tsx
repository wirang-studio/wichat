import type { ComponentProps, ReactNode } from "react";
import { cn } from "@/lib/utils";

type WorkspaceHeaderIconButtonProps = ComponentProps<"button"> & {
	children: ReactNode;
};

/** 36×36 icon control — workspace sidebar header & shell top bar. */
export function WorkspaceHeaderIconButton({
	className,
	children,
	...props
}: WorkspaceHeaderIconButtonProps) {
	return (
		<button
			type="button"
			className={cn(
				"flex size-10 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-foreground md:size-9",
				className,
			)}
			{...props}
		>
			{children}
		</button>
	);
}

export const workspaceHeaderIconClass = "size-[19px] md:size-[17px]";
