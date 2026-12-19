import { appApi } from "@/lib/api-server";
import type { LLMUsageSummary } from "@/lib/types";
import { UsageView } from "@/components/usage/usage-view";

export const dynamic = "force-dynamic";

export default async function UsoPage() {
  const summary = await appApi<LLMUsageSummary>("/v1/llm-usage/summary");
  return <UsageView summary={summary} />;
}
