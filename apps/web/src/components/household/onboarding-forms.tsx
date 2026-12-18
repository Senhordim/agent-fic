"use client";

import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ApiError, browserApi } from "@/lib/api";
import type { CreateHouseholdResponse } from "@/lib/types";

export function CreateHouseholdForm() {
  const router = useRouter();
  const [name, setName] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError(null);
    try {
      await browserApi<CreateHouseholdResponse>("/v1/households", {
        method: "POST",
        body: JSON.stringify({ name }),
      });
      router.replace("/inicio");
      router.refresh();
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Não foi possível conectar. Tente novamente.",
      );
      setLoading(false);
    }
  }

  return (
    <form onSubmit={onSubmit} className="space-y-3">
      <div className="space-y-1.5">
        <Label htmlFor="household-name">Nome da casa</Label>
        <Input
          id="household-name"
          name="household-name"
          autoComplete="organization"
          required
          maxLength={80}
          className="h-11"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
      </div>
      <p aria-live="polite" className="min-h-5 text-sm text-destructive">
        {error}
      </p>
      <Button type="submit" className="h-11 w-full" disabled={loading}>
        {loading ? "Criando..." : "Criar minha casa"}
      </Button>
    </form>
  );
}

export function AcceptInviteForm() {
  const router = useRouter();
  const [code, setCode] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError(null);
    try {
      await browserApi<CreateHouseholdResponse>("/v1/invites/accept", {
        method: "POST",
        body: JSON.stringify({ code }),
      });
      router.replace("/inicio");
      router.refresh();
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Não foi possível conectar. Tente novamente.",
      );
      setLoading(false);
    }
  }

  return (
    <form onSubmit={onSubmit} className="space-y-3">
      <div className="space-y-1.5">
        <Label htmlFor="invite-code-input">Código do convite</Label>
        <Input
          id="invite-code-input"
          name="invite-code-input"
          autoComplete="off"
          autoCapitalize="characters"
          placeholder="XXXX-XXXX-XXXX-XXXX"
          required
          className="h-11 font-mono uppercase"
          value={code}
          onChange={(e) => setCode(e.target.value)}
        />
      </div>
      <p aria-live="polite" className="min-h-5 text-sm text-destructive">
        {error}
      </p>
      <Button type="submit" className="h-11 w-full" disabled={loading}>
        {loading ? "Entrando..." : "Entrar com convite"}
      </Button>
    </form>
  );
}
