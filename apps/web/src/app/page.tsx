import { redirect } from "next/navigation";
import { ApiError, serverApi } from "@/lib/api-server";
import type { MeResponse } from "@/lib/types";

export const dynamic = "force-dynamic";

export default async function Home() {
  let me: MeResponse;
  try {
    me = await serverApi<MeResponse>("/v1/me");
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      redirect("/entrar");
    }
    throw err;
  }
  redirect(me.household === null ? "/onboarding" : "/inicio");
}
