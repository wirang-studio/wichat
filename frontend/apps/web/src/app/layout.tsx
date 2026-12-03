import type { Metadata, Viewport } from "next";
import { cookies } from "next/headers";
import { ThemeProvider } from "@/components/theme-provider";
import { VisualViewportSync } from "@/components/layout/visual-viewport-sync";
import { Toaster } from "@/components/ui/sonner";
import { LOCALE_COOKIE, localeFromCookie } from "@/integrations/i18n/locale";
import { AppProviders } from "@/integrations/tanstack-query/providers";
import { appSans } from "@/lib/fonts/app-sans";
import { geistMono } from "@/lib/fonts/geist-mono";
import { I18nProvider } from "@wichat/i18n";
import "./globals.css";

export const viewport: Viewport = {
	width: "device-width",
	initialScale: 1,
	viewportFit: "cover",
	interactiveWidget: "resizes-content",
};

export const metadata: Metadata = {
	title: "WiChat",
	description: "Self-hosted team communication",
	icons: {
		icon: [
			{ url: "/favicon/favicon.ico", sizes: "any" },
			{ url: "/favicon/favicon-32x32.png", sizes: "32x32", type: "image/png" },
			{ url: "/favicon/favicon-16x16.png", sizes: "16x16", type: "image/png" },
		],
		apple: [{ url: "/favicon/apple-touch-icon.png", sizes: "180x180" }],
	},
	manifest: "/favicon/site.webmanifest",
};

export default async function RootLayout({ children }: { children: React.ReactNode }) {
	const jar = await cookies();
	const locale = localeFromCookie(jar.get(LOCALE_COOKIE)?.value);

	return (
		<html
			lang={locale}
			suppressHydrationWarning
			className={`${appSans.variable} ${geistMono.variable} h-full overscroll-none antialiased`}
		>
			<body
				className={`${appSans.className} flex h-[var(--app-viewport-h,100dvh)] min-h-0 flex-col overflow-hidden overscroll-none bg-background font-sans text-foreground`}
				suppressHydrationWarning
			>
				<VisualViewportSync />
				<ThemeProvider
					attribute="class"
					defaultTheme="dark"
					forcedTheme="dark"
					enableSystem={false}
					storageKey="wichat-theme"
					disableTransitionOnChange
				>
					<I18nProvider locale={locale}>
						<AppProviders>
							{children}
							<Toaster />
						</AppProviders>
					</I18nProvider>
				</ThemeProvider>
			</body>
		</html>
	);
}
