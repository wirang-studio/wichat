import localFont from "next/font/local";

/**
 * Default WiChat UI font (Inter) — self-hosted, wired from root `layout.tsx`.
 *
 * Variable font file committed in-repo (from @fontsource-variable/inter,
 * latin subset, wght 100–900) so `next build` never fetches Google Fonts.
 * The Google Fonts fetch flaked twice and failed CD (30 Nov, 2 Dec) —
 * local files remove that network dependency entirely.
 */
export const appSans = localFont({
	src: "./inter-latin-wght-normal.woff2",
	display: "swap",
	variable: "--font-inter",
	weight: "100 900",
});
