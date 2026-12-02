import localFont from "next/font/local";

/**
 * Monospace font (Geist Mono) — self-hosted, same reason as `app-sans.ts`:
 * the previous `next/font/google` import fetched from Google Fonts at build
 * time and could flake CD. Variable font file committed in-repo (from
 * @fontsource-variable/geist-mono, latin subset, wght 100–900).
 *
 * Single shared instance: `layout.tsx` and `global-error.tsx` both used
 * to instantiate Geist_Mono inline with identical options.
 */
export const geistMono = localFont({
	src: "./geist-mono-latin-wght-normal.woff2",
	display: "swap",
	variable: "--font-geist-mono",
	weight: "100 900",
});
