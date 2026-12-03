"use client";

import type { Virtualizer } from "@tanstack/react-virtual";
import { useCallback, useState, type ReactNode, type RefObject } from "react";
import { CompactScrollIndicator } from "@/components/ui/compact-scroll-indicator";
import { cn } from "@/lib/utils";

export const MESSAGE_LIST_GUTTER_CLASS =
	"mx-auto flex w-full max-w-4xl flex-col px-4 py-3 md:px-5 md:py-4 lg:max-w-5xl lg:px-6";

type MessageListProps = {
	children?: ReactNode;
	header?: ReactNode;
	scrollRef?: RefObject<HTMLDivElement | null>;
	contentRef?: RefObject<HTMLDivElement | null>;
	onScroll?: () => void;
	className?: string;
	innerClassName?: string;
	virtualizer?: Virtualizer<HTMLDivElement, HTMLDivElement>;
	renderVirtualItem?: (index: number) => ReactNode;
};

export function MessageList({
	children,
	header,
	scrollRef,
	contentRef,
	onScroll,
	className,
	innerClassName,
	virtualizer,
	renderVirtualItem,
}: MessageListProps) {
	const [scrollElement, setScrollElement] = useState<HTMLDivElement | null>(null);
	const handleScrollRef = useCallback(
		(node: HTMLDivElement | null) => {
			setScrollElement(node);
			if (scrollRef) {
				scrollRef.current = node;
			}
		},
		[scrollRef],
	);

	if (virtualizer && renderVirtualItem) {
		const virtualItems = virtualizer.getVirtualItems();
		const totalSize = virtualizer.getTotalSize();

		return (
			<div className="relative flex min-h-0 flex-1 flex-col">
				<div
					ref={handleScrollRef}
					onScroll={onScroll}
					className={cn(
						"overlay-scroll min-h-0 flex-1 overflow-x-hidden overflow-y-auto md:[scrollbar-gutter:stable]",
						className,
					)}
				>
					<div ref={contentRef} className={cn(MESSAGE_LIST_GUTTER_CLASS, innerClassName)}>
						{header}
						{virtualItems.length > 0 ? (
							<div
								style={{
									height: `${totalSize}px`,
									width: "100%",
									position: "relative",
								}}
							>
								{virtualItems.map((virtualRow) => (
									<div
										key={virtualRow.key}
										data-index={virtualRow.index}
										ref={virtualizer.measureElement}
										style={{
											position: "absolute",
											top: 0,
											left: 0,
											width: "100%",
											transform: `translateY(${virtualRow.start}px)`,
										}}
									>
										{renderVirtualItem(virtualRow.index)}
									</div>
								))}
							</div>
						) : (
							children
						)}
					</div>
				</div>
				<CompactScrollIndicator scrollElement={scrollElement} />
			</div>
		);
	}

	return (
		<div className="relative flex min-h-0 flex-1 flex-col">
			<div
				ref={handleScrollRef}
				onScroll={onScroll}
				className={cn(
					"overlay-scroll min-h-0 flex-1 overflow-x-hidden overflow-y-auto md:[scrollbar-gutter:stable]",
					className,
				)}
			>
				<div ref={contentRef} className={cn(MESSAGE_LIST_GUTTER_CLASS, innerClassName)}>
					{header}
					{children}
				</div>
			</div>
			<CompactScrollIndicator scrollElement={scrollElement} />
		</div>
	);
}
