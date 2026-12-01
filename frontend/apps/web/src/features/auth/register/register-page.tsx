"use client";

import Link from "next/link";
import { useTranslation } from "react-i18next";
import { AuthSessionLayout } from "@/features/auth/components/auth-session-layout";
import { authPathWithReturn, postAuthRedirectPath } from "@/lib/auth-invite";
import { authLeadSwitchClass, authLinkClass } from "@/lib/form-field-styles";
import { RegisterForm } from "./register-form";

export function RegisterPage({
	notice,
	authReturnTo = "/",
}: {
	notice?: string;
	authReturnTo?: string;
}) {
	const { t } = useTranslation();
	const fromInvite = authReturnTo.startsWith("/invite/");
	const loginHref = fromInvite ? authPathWithReturn("/sign-in", authReturnTo) : "/sign-in";

	const lead = (
		<p className={authLeadSwitchClass}>
			<span>{t("auth.have_account")}</span>
			<Link href={loginHref} className={authLinkClass}>
				{t("auth.to_login")}
			</Link>
		</p>
	);

	return (
		<AuthSessionLayout
			headline={t("auth.title_register")}
			lead={lead}
			notice={notice}
			authenticatedRedirectTo={postAuthRedirectPath(authReturnTo)}
		>
			<RegisterForm authReturnTo={authReturnTo} />
		</AuthSessionLayout>
	);
}
