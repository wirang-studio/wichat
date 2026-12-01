"use client";

import { isAppLocale, SUPPORTED_LOCALES, type AppLocale } from "@wichat/i18n/locale";
import { useCallback } from "react";
import { useTranslation } from "react-i18next";
import {
	Select,
	SelectContent,
	SelectItem,
	SelectTrigger,
	SelectValue,
} from "@/components/ui/select";
import { applyAppLocale } from "@/integrations/i18n/apply-app-locale";
import { appSans } from "@/lib/fonts/app-sans";
import { authSelectGhostTriggerClass } from "@/lib/form-field-styles";
import { cn } from "@/lib/utils";

const localeFont = appSans.className;

function activeLocaleFromI18n(language: string | undefined): AppLocale {
	if (!language) {
		return "en";
	}
	const base = language.split("-")[0];
	if (isAppLocale(base)) {
		return base;
	}
	if (isAppLocale(language)) {
		return language;
	}
	const prefix = SUPPORTED_LOCALES.find((entry) => language.startsWith(`${entry.code}-`));
	return prefix?.code ?? "en";
}

function useLocaleSwitch() {
	const { t, i18n } = useTranslation();
	const active = activeLocaleFromI18n(i18n.resolvedLanguage ?? i18n.language);

	const choose = useCallback(
		async (locale: AppLocale) => {
			if (locale === active) {
				return;
			}
			await applyAppLocale(locale, i18n);
		},
		[active, i18n],
	);

	return { t, active, choose };
}

export function LocaleSwitcher() {
	const { t, active, choose } = useLocaleSwitch();

	return (
		<Select
			value={active}
			modal={false}
			onValueChange={(value) => {
				if (value) {
					void choose(value as AppLocale);
				}
			}}
		>
			<SelectTrigger
				size="sm"
				aria-label={t("locale.label")}
				className={cn(
					localeFont,
					authSelectGhostTriggerClass,
					"inline-flex w-auto shrink-0 gap-0.5 data-[popup-open]:border-transparent data-[popup-open]:text-foreground",
				)}
			>
				<SelectValue placeholder={t("locale.label")}>
					{(val) => (val ? String(val).toUpperCase() : t("locale.label"))}
				</SelectValue>
			</SelectTrigger>
			<SelectContent align="end" className={cn(localeFont, "w-44 min-w-44")}>
				{SUPPORTED_LOCALES.map((entry) => (
					<SelectItem key={entry.code} value={entry.code}>
						{entry.nativeLabel}
					</SelectItem>
				))}
			</SelectContent>
		</Select>
	);
}
