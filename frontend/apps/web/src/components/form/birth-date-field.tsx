"use client";

import { FieldLabelContent } from "@/components/form/field-label";
import { FormControl, FormField, FormItem, FormMessage } from "@/components/ui/form";
import {
	Select,
	SelectContent,
	SelectItem,
	SelectTrigger,
	SelectValue,
} from "@/components/ui/select";
import { birthDateMonthOptions } from "@/lib/birth-date-options";
import { useId, useMemo } from "react";
import type { Control, FieldPath, FieldValues } from "react-hook-form";
import { useTranslation } from "react-i18next";

type BirthDateOption = { value: string; label: string };

const currentYear = new Date().getFullYear();
const YEARS: BirthDateOption[] = Array.from({ length: 100 }, (_, i) => {
	const y = String(currentYear - i);
	return { value: y, label: y };
});
const DAYS: BirthDateOption[] = Array.from({ length: 31 }, (_, i) => {
	const d = String(i + 1).padStart(2, "0");
	return { value: d, label: d };
});

type BirthDateFieldProps<T extends FieldValues> = {
	control: Control<T>;
	dayName: FieldPath<T>;
	monthName: FieldPath<T>;
	yearName: FieldPath<T>;
	label: string;
	dayPlaceholder: string;
	monthPlaceholder: string;
	yearPlaceholder: string;
	labelClassName?: string;
	selectClassName: string;
	required?: boolean;
};

type BirthDatePartConfig<T extends FieldValues> = {
	name: FieldPath<T>;
	options: BirthDateOption[];
	placeholder: string;
	showMessage?: boolean;
};

export function BirthDateField<T extends FieldValues>({
	control,
	dayName,
	monthName,
	yearName,
	label,
	dayPlaceholder,
	monthPlaceholder,
	yearPlaceholder,
	labelClassName,
	selectClassName,
	required = false,
}: BirthDateFieldProps<T>) {
	const { i18n } = useTranslation();
	const labelId = useId();
	const months = useMemo(() => birthDateMonthOptions(i18n.language), [i18n.language]);

	const parts: BirthDatePartConfig<T>[] = [
		{ name: dayName, options: DAYS, placeholder: dayPlaceholder },
		{ name: monthName, options: months, placeholder: monthPlaceholder },
		{ name: yearName, options: YEARS, placeholder: yearPlaceholder, showMessage: true },
	];

	return (
		<div
			role="group"
			aria-labelledby={labelId}
			className="@container flex min-w-0 flex-col gap-1 sm:gap-1.5"
		>
			<span id={labelId} className={labelClassName}>
				<FieldLabelContent required={required}>{label}</FieldLabelContent>
			</span>
			<div className="grid min-w-0 grid-cols-[minmax(0,0.8fr)_minmax(0,1.4fr)_minmax(0,0.95fr)] gap-1 sm:gap-2">
				{parts.map((part) => (
					<FormField
						key={part.name}
						control={control}
						name={part.name}
						render={({ field }) => (
							<FormItem className="gap-0">
								<Select
									value={field.value || null}
									items={part.options}
									modal={false}
									onValueChange={(nextValue) => {
										field.onChange(nextValue ?? "");
									}}
								>
									<FormControl>
										<SelectTrigger
											className={selectClassName}
											aria-label={part.placeholder}
											aria-required={required}
										>
											<SelectValue placeholder={part.placeholder} />
										</SelectTrigger>
									</FormControl>
									<SelectContent className="min-w-[max(var(--anchor-width),5.5rem)]">
										{part.options.map((opt) => (
											<SelectItem key={opt.value} value={opt.value}>
												{opt.label}
											</SelectItem>
										))}
									</SelectContent>
								</Select>
								{part.showMessage ? <FormMessage /> : null}
							</FormItem>
						)}
					/>
				))}
			</div>
		</div>
	);
}
