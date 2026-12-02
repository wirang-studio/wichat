"use client";

import { useQuery } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useEffect, useRef, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { getAccessToken } from "@/integrations/api-client";
import { AuthShell } from "@/features/auth/components/auth-shell";
import { authPageBackdropClass } from "@/lib/form-field-styles";
import { useMounted } from "@/hooks/use-mounted";
import { translateError } from "@/integrations/i18n/translate-error";
import * as authQuery from "@/services/auth/auth.query";

type AuthSessionLayoutProps = {
	headline: string;
	lead?: ReactNode;
	inviteBanner?: ReactNode;
	notice?: string;
	authenticatedRedirectTo?: string;
	redirectIfUnauthenticated?: boolean;
	children: ReactNode;
};

export function AuthSessionLayout({
	headline,
	lead,
	inviteBanner,
	notice,
	authenticatedRedirectTo = "/",
	redirectIfUnauthenticated = false,
	children,
}: AuthSessionLayoutProps) {
	const { t } = useTranslation();
	const router = useRouter();
	const mounted = useMounted();
	const redirectedRef = useRef(false);
	const session = useQuery({ ...authQuery.sessionQueryOpts(), enabled: mounted });

	useEffect(() => {
		if (redirectedRef.current || !session.data || !getAccessToken()) {
			return;
		}
		redirectedRef.current = true;
		router.replace(authenticatedRedirectTo);
	}, [authenticatedRedirectTo, router, session.data]);

	useEffect(() => {
		if (!redirectIfUnauthenticated || session.isPending || session.data) {
			return;
		}
		if (!session.isPending && !session.data) {
			router.replace("/sign-in");
		}
	}, [redirectIfUnauthenticated, router, session.data, session.isPending]);

	if (!mounted || session.isPending || (session.data && getAccessToken())) {
		return <div className={authPageBackdropClass} aria-hidden suppressHydrationWarning />;
	}

	if (redirectIfUnauthenticated && !session.isPending && !session.data) {
		return <div className={authPageBackdropClass} aria-hidden suppressHydrationWarning />;
	}

	if (session.isError && redirectIfUnauthenticated) {
		return <p className="text-destructive p-6 text-sm">{translateError(t, session.error)}</p>;
	}

	return (
		<AuthShell
			headline={headline}
			lead={lead ?? null}
			inviteBanner={inviteBanner ?? null}
			notice={notice ? t(notice, { defaultValue: t("error.unknown") }) : null}
		>
			{children}
		</AuthShell>
	);
}
