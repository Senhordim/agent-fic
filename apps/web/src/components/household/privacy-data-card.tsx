"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Download, ShieldCheck, Trash2 } from "lucide-react";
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
import { todayISO } from "@/lib/format";
import type { HouseholdExportResponse } from "@/lib/types";

type DangerAction = "house" | "account" | null;

function slugify(value: string): string {
  return (
    value
      .normalize("NFD")
      .replace(/[\u0300-\u036f]/g, "")
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-+|-+$/g, "") || "casa"
  );
}

export function PrivacyDataCard({
  isOwner,
  householdName,
}: {
  isOwner: boolean;
  householdName: string;
}) {
  const router = useRouter();
  const [exporting, setExporting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [dialog, setDialog] = useState<DangerAction>(null);
  const [busy, setBusy] = useState(false);

  function message(err: unknown, fallback: string): string {
    return err instanceof ApiError ? err.message : fallback;
  }

  async function downloadExport() {
    setExporting(true);
    setError(null);
    try {
      const data = await browserApi<HouseholdExportResponse>("/v1/households/export");
      const blob = new Blob([JSON.stringify(data, null, 2)], {
        type: "application/json",
      });
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = `financas-${slugify(householdName)}-${todayISO()}.json`;
      document.body.appendChild(link);
      link.click();
      link.remove();
      window.setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (err) {
      setError(message(err, "Não foi possível exportar os dados. Tente novamente."));
    } finally {
      setExporting(false);
    }
  }

  async function deleteHousehold() {
    setBusy(true);
    setError(null);
    try {
      await browserApi<void>("/v1/households", { method: "DELETE" });
      setDialog(null);
      router.replace("/onboarding");
      router.refresh();
    } catch (err) {
      setError(message(err, "Não foi possível excluir a casa. Tente novamente."));
      setDialog(null);
    } finally {
      setBusy(false);
    }
  }

  async function deleteAccount() {
    setBusy(true);
    setError(null);
    try {
      await browserApi<void>("/v1/me", { method: "DELETE" });
      setDialog(null);
      router.replace("/entrar");
      router.refresh();
    } catch (err) {
      setError(message(err, "Não foi possível excluir a conta. Tente novamente."));
      setDialog(null);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card data-testid="privacy-data-card">
      <CardHeader className="space-y-1">
        <CardTitle className="flex items-center gap-2">
          <ShieldCheck className="size-4 text-muted-foreground" aria-hidden="true" />
          Privacidade e dados
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <p className="text-xs text-muted-foreground">
          Baixe uma cópia dos dados da casa em JSON ou exclua dados. Veja detalhes na{" "}
          <Link href="/privacidade" className="font-medium text-foreground underline underline-offset-2">
            Política de Privacidade
          </Link>
          .
        </p>
        <Button
          variant="outline"
          className="h-11 w-full"
          onClick={downloadExport}
          disabled={exporting}
        >
          <Download className="size-4" aria-hidden="true" />
          {exporting ? "Preparando exportação..." : "Baixar dados da casa (JSON)"}
        </Button>
        <div className="space-y-2 border-t pt-3">
          <p className="text-xs font-medium text-destructive">Zona de risco</p>
          {isOwner && (
            <Button
              variant="destructive"
              className="h-11 w-full"
              onClick={() => setDialog("house")}
              disabled={busy}
            >
              <Trash2 className="size-4" aria-hidden="true" />
              Excluir casa
            </Button>
          )}
          <Button
            variant="destructive"
            className="h-11 w-full"
            onClick={() => setDialog("account")}
            disabled={busy}
          >
            <Trash2 className="size-4" aria-hidden="true" />
            Excluir minha conta
          </Button>
        </div>
        <p aria-live="polite" className="min-h-5 text-sm text-destructive">
          {error}
        </p>
      </CardContent>

      <AlertDialog
        open={dialog !== null}
        onOpenChange={(open) => {
          if (!open && !busy) setDialog(null);
        }}
      >
        <AlertDialogContent>
          {dialog === "house" ? (
            <>
              <AlertDialogHeader>
                <AlertDialogTitle>Excluir casa?</AlertDialogTitle>
                <AlertDialogDescription>
                  Isso apaga permanentemente {householdName} e todos os dados financeiros,
                  conversas e membros. Não é possível desfazer.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel disabled={busy}>Cancelar</AlertDialogCancel>
                <AlertDialogAction onClick={deleteHousehold} disabled={busy}>
                  {busy ? "Excluindo..." : "Excluir definitivamente"}
                </AlertDialogAction>
              </AlertDialogFooter>
            </>
          ) : (
            <>
              <AlertDialogHeader>
                <AlertDialogTitle>Excluir minha conta?</AlertDialogTitle>
                <AlertDialogDescription>
                  Sua conta será apagada permanentemente.
                  {isOwner
                    ? " Como você é dono(a) da casa, a casa e todos os dados dela também serão apagados."
                    : " Você sairá da casa atual."}{" "}
                  Não é possível desfazer.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel disabled={busy}>Cancelar</AlertDialogCancel>
                <AlertDialogAction onClick={deleteAccount} disabled={busy}>
                  {busy ? "Excluindo..." : "Excluir conta definitivamente"}
                </AlertDialogAction>
              </AlertDialogFooter>
            </>
          )}
        </AlertDialogContent>
      </AlertDialog>
    </Card>
  );
}
