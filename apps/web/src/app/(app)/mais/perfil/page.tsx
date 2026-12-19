import { appApi } from "@/lib/api-server";
import type { MeResponse } from "@/lib/types";
import { ProfileView } from "@/components/profile/profile-view";

export const dynamic = "force-dynamic";

export default async function PerfilPage() {
  const me = await appApi<MeResponse>("/v1/me");
  return <ProfileView user={me.user} household={me.household} />;
}
