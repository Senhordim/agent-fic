import { redirect } from "next/navigation";
import { ApiError, serverApi } from "@/lib/api-server";
import type { MeResponse } from "@/lib/types";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import {
  AcceptInviteForm,
  CreateHouseholdForm,
} from "@/components/household/onboarding-forms";

export const dynamic = "force-dynamic";

export default async function OnboardingPage() {
  let me: MeResponse;
  try {
    me = await serverApi<MeResponse>("/v1/me");
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      redirect("/entrar");
    }
    throw err;
  }
  if (me.household !== null) {
    redirect("/inicio");
  }

  return (
    <main className="mx-auto w-full max-w-sm space-y-6 px-4 py-8">
      <div className="space-y-1">
        <h1 className="text-xl font-semibold">Vamos começar</h1>
        <p className="text-sm text-muted-foreground">
          Crie a casa da sua família ou entre com um convite.
        </p>
      </div>
      <Card>
        <CardHeader>
          <CardTitle>Criar minha casa</CardTitle>
          <CardDescription>
            Você será dono(a) da casa e poderá convidar outras pessoas.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <CreateHouseholdForm />
        </CardContent>
      </Card>
      <Card>
        <CardHeader>
          <CardTitle>Entrar com um convite</CardTitle>
          <CardDescription>
            Recebeu um código? Digite abaixo para entrar na casa.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <AcceptInviteForm />
        </CardContent>
      </Card>
    </main>
  );
}
