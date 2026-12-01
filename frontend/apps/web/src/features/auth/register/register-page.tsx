"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { StatusScreen } from "@/components/status/status-screen";
import { Button } from "@/components/ui/button";
import { AuthSessionLayout } from "@/features/auth/components/auth-session-layout";
import {
	inviteTokenFromReturnPath,
	isInviteOnlyRegistrationBlocked,
} from "@/features/auth/lib/registration-policy";
import { translateError } from "@/integrations/i18n/translate-error";
import { authPathWithReturn, postAuthRedirectPath } from "@/lib/auth-invite";
import { authLeadSwitchClass, authLinkClass, authSubmitClass } from "@/lib/form-field-styles";
import { instancePolicyQueryOpts } from "@/services/auth/auth.query";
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
	const inviteToken = inviteTokenFromReturnPath(authReturnTo);
	const {
		data: policy,
		isSuccess: policyReady,
		isError: policyError,
		error: policyErr,
		refetch: refetchPolicy,
	} = useQuery(instancePolicyQueryOpts());

	const loginHref = fromInvite ? authPathWithReturn("/sign-in", authReturnTo) : "/sign-in";

	const lead = (
		<p className={authLeadSwitchClass}>
			<span>{t("auth.have_account")}</span>
			<Link href={loginHref} className={authLinkClass}>
				{t("auth.to_login")}
			</Link>
		</p>
	);

	const blocked = policyReady && isInviteOnlyRegistrationBlocked(policy, inviteToken);

	if (policyError) {
		return (
			<AuthSessionLayout
				headline={t("auth.title_register")}
				lead={lead}
				notice={notice}
				authenticatedRedirectTo={postAuthRedirectPath(authReturnTo)}
			>
				<div className="space-y-3 text-center">
					<p role="alert" className="text-destructive text-xs font-medium">
						{translateError(t, policyErr)}
					</p>
					<Button type="button" onClick={() => void refetchPolicy()} className={authSubmitClass}>
						{t("common.retry")}
					</Button>
				</div>
			</AuthSessionLayout>
		);
	}

	if (blocked) {
		return <StatusScreen variant="forbidden" hideActions />;
	}

	return (
		<AuthSessionLayout
			headline={t("auth.title_register")}
			lead={lead}
			notice={notice}
			authenticatedRedirectTo={postAuthRedirectPath(authReturnTo)}
		>
			<RegisterForm authReturnTo={authReturnTo} inviteToken={inviteToken} />
		</AuthSessionLayout>
	);
}
