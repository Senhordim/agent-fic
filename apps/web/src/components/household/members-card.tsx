"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { ApiError, browserApi } from "@/lib/api";
import type { Member } from "@/lib/types";

function roleLabel(role: string) {
  return role === "owner" ? "Dono(a)" : "Membro";
}

function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  return ((parts[0]?.[0] ?? "") + (parts.length > 1 ? parts[parts.length - 1]?.[0] ?? "" : "")).toUpperCase() || "U";
}

export function MembersCard({
  householdName,
  currentRole,
  members,
  canRemove,
  currentUserId,
}: {
  householdName: string;
  currentRole: string;
  members: Member[];
  canRemove: boolean;
  currentUserId: string;
}) {
  const router = useRouter();
  const [target, setTarget] = useState<Member | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function confirmRemove() {
    if (!target) return;
    setLoading(true);
    setError(null);
    try {
      await browserApi<void>(`/v1/households/members/${target.id}`, {
        method: "DELETE",
      });
      setTarget(null);
      router.refresh();
    } catch (err) {
      setError(
        err instanceof ApiError
          ? err.message
          : "Não foi possível remover o membro. Tente novamente.",
      );
      setTarget(null);
    } finally {
      setLoading(false);
    }
  }

  return (
    <Card>
      <CardHeader className="space-y-1">
        <div className="flex min-w-0 flex-wrap items-center justify-between gap-2">
          <h2 className="min-w-0 truncate font-display text-lg font-bold">{householdName}</h2>
          <Badge variant={currentRole === "owner" ? "amber" : "outline"}>{roleLabel(currentRole)}</Badge>
        </div>
        <p className="text-sm text-muted-foreground">
          Você é{" "}
          <span data-testid="my-role" className="font-medium text-foreground">
            {roleLabel(currentRole)}
          </span>{" "}
          da casa · {members.length} {members.length === 1 ? "membro" : "membros"}
        </p>
      </CardHeader>
      <CardContent className="space-y-2">
        <ul className="divide-y">
          {members.map((m) => (
            <li key={m.id} className="flex min-w-0 items-center justify-between gap-3 py-3">
              <div className="flex min-w-0 items-center gap-3">
                <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-brand-soft text-sm font-semibold text-brand-text" aria-hidden="true">
                  {initials(m.name)}
                </span>
                <div className="min-w-0">
                  <p className="flex flex-wrap items-center gap-2">
                    <span className="truncate text-sm font-medium">{m.name}</span>
                    <Badge variant={m.role === "owner" ? "amber" : "outline"} aria-label={`Papel: ${roleLabel(m.role)}`}>
                      {roleLabel(m.role)}
                    </Badge>
                  </p>
                  <p className="truncate text-xs text-muted-foreground">{m.email}</p>
                </div>
              </div>
              {canRemove && m.id !== currentUserId && (
                <Button
                  variant="outline"
                  className="h-11 shrink-0"
                  onClick={() => setTarget(m)}
                >
                  Remover
                </Button>
              )}
            </li>
          ))}
        </ul>
        <p aria-live="polite" className="min-h-5 text-sm text-destructive">
          {error}
        </p>
        <AlertDialog
          open={target !== null}
          onOpenChange={(open) => {
            if (!open) setTarget(null);
          }}
        >
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>Remover {target?.name}?</AlertDialogTitle>
              <AlertDialogDescription>
                Essa pessoa perde o acesso aos dados da casa e volta para o
                onboarding.
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel>Cancelar</AlertDialogCancel>
              <AlertDialogAction onClick={confirmRemove} disabled={loading}>
                Confirmar remoção
              </AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </CardContent>
    </Card>
  );
}
