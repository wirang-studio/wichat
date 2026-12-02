import { redirect } from "next/navigation";
import { APP_DISCOVERY_PATH } from "@/lib/app-routes";

export default function HomePage() {
	redirect(APP_DISCOVERY_PATH);
}
