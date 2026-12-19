import { appApi } from "@/lib/api-server";
import type { AlertsResponse } from "@/lib/types";
import { AlertsView } from "@/components/alerts/alerts-view";

export const dynamic = "force-dynamic";

export default async function AlertasPage() {
  const data = await appApi<AlertsResponse>("/v1/alerts");
  return <AlertsView alerts={data.items} unreadCount={data.unread_count} />;
}
