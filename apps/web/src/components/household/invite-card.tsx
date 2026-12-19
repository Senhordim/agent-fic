"use client";

import { useState } from "react";
import { Check, Copy } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { ApiError, browserApi } from "@/lib/api";
import type { InviteResponse } from "@/lib/types";

export function InviteCard() {
  const [invite, setInvite] = useState<InviteResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [copied, setCopied] = useState(false);

  async function copyCode() {
    if (!invite) return;
    try {
      await navigator.clipboard.writeText(invite.code);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(false);
    }
  }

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
          <div className="space-y-2 rounded-lg bg-muted p-3">
            <div className="flex min-w-0 items-center justify-center gap-2">
              <code
                data-testid="invite-code"
                className="select-all font-mono text-lg font-semibold tracking-wider"
              >
                {invite.code}
              </code>
              <Button
                variant="ghost"
                size="icon"
                className="size-11 shrink-0"
                onClick={copyCode}
                aria-label={copied ? "Código copiado" : "Copiar código"}
                title={copied ? "Código copiado" : "Copiar código"}
              >
                {copied ? (
                  <Check className="size-4 text-brand-text" aria-hidden="true" />
                ) : (
                  <Copy className="size-4" aria-hidden="true" />
                )}
              </Button>
            </div>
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
