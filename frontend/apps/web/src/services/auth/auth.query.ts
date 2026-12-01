import { queryOptions } from "@tanstack/react-query";
import { Q_SESSION } from "@/services/auth/auth.key";
import { getSession } from "@/services/auth/auth.service";

export const sessionQueryOpts = () =>
	queryOptions({
		queryKey: [Q_SESSION],
		queryFn: getSession,
		staleTime: 60_000,
		retry: false,
	});
