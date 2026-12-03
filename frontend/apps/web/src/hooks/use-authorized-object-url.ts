"use client";

import { useEffect, useState } from "react";
import { ensureAccessToken, getAccessToken } from "@/integrations/api-client";

const PRIVATE_CHANNEL_FILE_RE = /\/files\/[^/]+\/channels\//;
const MAX_CACHED_OBJECT_URLS = 200;

const resolvedBlobCache = new Map<string, string>();
const inflightRequests = new Map<string, Promise<string>>();

function isPrivateChannelObjectUrl(url: string): boolean {
	return (
		Boolean(url) &&
		!url.startsWith("blob:") &&
		!url.startsWith("data:") &&
		PRIVATE_CHANNEL_FILE_RE.test(url)
	);
}

function cacheBlobUrl(sourceUrl: string, blobUrl: string) {
	if (resolvedBlobCache.has(sourceUrl)) {
		resolvedBlobCache.delete(sourceUrl);
	}
	resolvedBlobCache.set(sourceUrl, blobUrl);
	while (resolvedBlobCache.size > MAX_CACHED_OBJECT_URLS) {
		const oldestKey = resolvedBlobCache.keys().next().value;
		if (!oldestKey) break;
		const oldestBlob = resolvedBlobCache.get(oldestKey);
		resolvedBlobCache.delete(oldestKey);
		if (oldestBlob) {
			URL.revokeObjectURL(oldestBlob);
		}
	}
}

async function fetchAuthorizedBlobUrl(sourceUrl: string): Promise<string> {
	const cached = resolvedBlobCache.get(sourceUrl);
	if (cached) return cached;

	const existing = inflightRequests.get(sourceUrl);
	if (existing) return existing;

	const req = (async () => {
		const token = (await ensureAccessToken().catch(() => null)) || getAccessToken();
		const headers = new Headers();
		if (token) {
			headers.set("Authorization", `Bearer ${token}`);
		}
		const res = await fetch(sourceUrl, { headers, credentials: "include" });
		if (!res.ok) {
			throw new Error(`HTTP ${res.status}`);
		}
		const blob = await res.blob();
		const blobUrl = URL.createObjectURL(blob);
		cacheBlobUrl(sourceUrl, blobUrl);
		return blobUrl;
	})();

	inflightRequests.set(sourceUrl, req);
	try {
		return await req;
	} finally {
		inflightRequests.delete(sourceUrl);
	}
}

/**
 * Resolves private `/files/.../channels/...` attachment URLs using Bearer auth
 * into a cached `blob:` URL so `<img>`, `<video>`, `<audio>`, and download links
 * work without exposing tokens in URLs or making channel attachments public.
 */
export function useAuthorizedObjectUrl(url: string): string {
	const needsAuth = isPrivateChannelObjectUrl(url);
	const cached = needsAuth ? (resolvedBlobCache.get(url) ?? "") : url;
	const [resolved, setResolved] = useState<{ sourceUrl: string; blobUrl: string }>({
		sourceUrl: url,
		blobUrl: cached,
	});

	useEffect(() => {
		if (!needsAuth || resolvedBlobCache.has(url)) {
			return;
		}
		let cancelled = false;
		void fetchAuthorizedBlobUrl(url)
			.then((nextUrl) => {
				if (!cancelled) {
					setResolved({ sourceUrl: url, blobUrl: nextUrl });
				}
			})
			.catch(() => {
				if (!cancelled) {
					setResolved({ sourceUrl: url, blobUrl: "" });
				}
			});
		return () => {
			cancelled = true;
		};
	}, [needsAuth, url]);

	if (!needsAuth) {
		return url;
	}
	if (cached) {
		return cached;
	}
	return resolved.sourceUrl === url ? resolved.blobUrl : "";
}
