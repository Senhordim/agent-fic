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
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { ApiError, browserApi } from "@/lib/api";
import type { Member } from "@/lib/types";

function roleLabel(role: string) {
  return role === "owner" ? "Dono(a)" : "Membro";
}

export function MembersCard({
  members,
  canRemove,
  currentUserId,
}: {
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
      <CardHeader>
        <CardTitle>Membros</CardTitle>
      </CardHeader>
      <CardContent className="space-y-2">
        <ul className="divide-y">
          {members.map((m) => (
            <li key={m.id} className="flex items-center justify-between gap-2 py-3">
              <div className="min-w-0">
                <p className="truncate font-medium">{m.name}</p>
                <p className="truncate text-xs text-muted-foreground">{m.email}</p>
                <p className="text-xs text-muted-foreground">{roleLabel(m.role)}</p>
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
