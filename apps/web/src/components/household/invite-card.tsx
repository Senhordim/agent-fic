"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { ApiError, browserApi } from "@/lib/api";
import type { InviteResponse } from "@/lib/types";

export function InviteCard() {
  const [invite, setInvite] = useState<InviteResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function generate() {
    setLoading(true);
    setError(null);
    try {
      const res = await browserApi<InviteResponse>("/v1/households/invites", {
        method: "POST",
      });
      setInvite(res);
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Não foi possível gerar o convite. Tente novamente.",
      );
    } finally {
      setLoading(false);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Convidar membro</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <p className="text-sm text-muted-foreground">
          Gere um código de uso único, válido por 7 dias, para outra pessoa entrar na casa.
        </p>
        {invite && (
          <div className="space-y-1 rounded-lg bg-muted p-3">
            <code
              data-testid="invite-code"
              className="block select-all text-center font-mono text-lg font-semibold tracking-wider"
            >
              {invite.code}
            </code>
            <p className="text-center text-xs text-muted-foreground">
              válido até{" "}
              {new Date(invite.expires_at).toLocaleDateString("pt-BR")}
            </p>
          </div>
        )}
        <p aria-live="polite" className="min-h-5 text-sm text-destructive">
          {error}
        </p>
        <Button className="h-11 w-full" onClick={generate} disabled={loading}>
          {loading
            ? "Gerando..."
            : invite
              ? "Gerar outro código"
              : "Gerar código de convite"}
        </Button>
      </CardContent>
    </Card>
  );
}
