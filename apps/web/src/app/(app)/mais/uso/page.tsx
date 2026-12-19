import { appApi } from "@/lib/api-server";
import type { LLMUsageSummary, MeResponse } from "@/lib/types";
import { UsageView } from "@/components/usage/usage-view";

export const dynamic = "force-dynamic";

export default async function UsoPage() {
  const [summary, rate, me] = await Promise.all([
    appApi<LLMUsageSummary>("/v1/llm-usage/summary"),
    appApi<{ allowed: boolean; used: number; limit: number }>("/v1/chat/rate-limit"),
    appApi<MeResponse>("/v1/me"),
  ]);
  return (
    <UsageView
      summary={summary}
      rateLimit={{ used: rate.used, limit: rate.limit }}
      isOwner={me.household?.role === "owner"}
    />
  );
}
