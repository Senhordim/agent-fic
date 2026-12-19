import { appApi } from "@/lib/api-server";
import type { ChatThreadsResponse } from "@/lib/types";
import { AgentHome } from "@/components/agent/agent-home";

export const dynamic = "force-dynamic";

export default async function AgentePage() {
  const data = await appApi<ChatThreadsResponse>("/v1/chat/threads");
  return <AgentHome threads={data.items} />;
}
