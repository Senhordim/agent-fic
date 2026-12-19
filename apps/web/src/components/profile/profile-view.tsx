"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { KeyRound, RotateCcw, ShieldAlert, Trash2, UserCircle } from "lucide-react";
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
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ApiError, browserApi } from "@/lib/api";
import { formatDateBR } from "@/lib/format";
import type { MeResponse, User } from "@/lib/types";

type DangerAction = "reset" | "delete" | null;

function roleLabel(role: string | undefined): string {
  if (role === "owner") return "Dono(a)";
  if (role === "member") return "Membro";
  return role ?? "—";
}

export function ProfileView({
  user,
  household,
}: {
  user: User;
  household: MeResponse["household"];
}) {
  const router = useRouter();
  const isOwner = household?.role === "owner";

  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [passwordError, setPasswordError] = useState<string | null>(null);
  const [passwordSuccess, setPasswordSuccess] = useState<string | null>(null);
  const [changing, setChanging] = useState(false);

  const [dialog, setDialog] = useState<DangerAction>(null);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function changePassword(e: FormEvent) {
    e.preventDefault();
    setPasswordError(null);
    setPasswordSuccess(null);
    if (newPassword !== confirmPassword) {
      setPasswordError("As senhas não coincidem.");
      return;
    }
    setChanging(true);
    try {
      await browserApi<void>("/v1/me/password", {
        method: "POST",
        body: JSON.stringify({
          current_password: currentPassword,
          new_password: newPassword,
        }),
      });
      setCurrentPassword("");
      setNewPassword("");
      setConfirmPassword("");
      setPasswordSuccess("Senha alterada com sucesso.");
    } catch (err) {
      setPasswordError(
        err instanceof ApiError ? err.message : "Não foi possível trocar a senha. Tente novamente.",
      );
    } finally {
      setChanging(false);
    }
  }

  async function resetAccount() {
    setBusy(true);
    setError(null);
    setMessage(null);
    try {
      await browserApi<void>("/v1/households/reset", { method: "POST" });
      setDialog(null);
      setMessage("Conta resetada: os dados da casa foram apagados.");
      router.refresh();
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Não foi possível resetar a conta. Tente novamente.",
      );
      setDialog(null);
    } finally {
      setBusy(false);
    }
  }

  async function deleteAccount() {
    setBusy(true);
    setError(null);
    setMessage(null);
    try {
      await browserApi<void>("/v1/me", { method: "DELETE" });
      setDialog(null);
      router.replace("/entrar");
      router.refresh();
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Não foi possível excluir a conta. Tente novamente.",
      );
      setDialog(null);
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="space-y-4 px-4 py-5 md:mx-auto md:grid md:max-w-4xl md:grid-cols-2 md:items-start md:gap-4 md:space-y-0 md:px-6 md:py-8">
      <div className="space-y-1 md:col-span-2">
        <h1 className="text-lg font-semibold md:text-2xl">Perfil</h1>
        <p className="text-xs text-muted-foreground">
          Seus dados, senha e opções da conta.
        </p>
      </div>

      <Card data-testid="profile-data" className="md:col-span-1">
        <CardHeader className="space-y-1">
          <CardTitle className="flex items-center gap-2">
            <UserCircle className="size-4 text-muted-foreground" aria-hidden="true" />
            Meus dados
          </CardTitle>
        </CardHeader>
        <CardContent>
          <dl className="space-y-3 text-sm">
            <div>
              <dt className="text-xs text-muted-foreground">Nome</dt>
              <dd className="font-medium">{user.name}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">E-mail</dt>
              <dd className="break-all font-medium">{user.email}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Casa</dt>
              <dd className="font-medium">{household?.name ?? "Sem casa"}</dd>
            </div>
            <div>
              <dt className="text-xs text-muted-foreground">Papel</dt>
              <dd className="font-medium">{roleLabel(household?.role)}</dd>
            </div>
            {user.created_at && (
              <div>
                <dt className="text-xs text-muted-foreground">Conta criada em</dt>
                <dd className="font-medium">{formatDateBR(user.created_at)}</dd>
              </div>
            )}
          </dl>
          <p className="mt-3 text-xs text-muted-foreground">
            Para exportar os dados da casa ou excluir a casa, acesse{" "}
            <Link href="/mais/casa" className="font-medium text-foreground underline underline-offset-2">
              Mais → Casa
            </Link>
            . Veja também a{" "}
            <Link href="/privacidade" className="font-medium text-foreground underline underline-offset-2">
              Política de Privacidade
            </Link>
            .
          </p>
        </CardContent>
      </Card>

      <Card className="md:col-span-1">
        <CardHeader className="space-y-1">
          <CardTitle className="flex items-center gap-2">
            <KeyRound className="size-4 text-muted-foreground" aria-hidden="true" />
            Alterar senha
          </CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={changePassword} className="space-y-3">
            <div className="space-y-1.5">
              <Label htmlFor="current-password">Senha atual</Label>
              <Input
                id="current-password"
                type="password"
                autoComplete="current-password"
                required
                className="h-11"
                value={currentPassword}
                onChange={(e) => setCurrentPassword(e.target.value)}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="new-password">Nova senha</Label>
              <Input
                id="new-password"
                type="password"
                autoComplete="new-password"
                required
                minLength={8}
                maxLength={128}
                className="h-11"
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
              />
              <p className="text-xs text-muted-foreground">Mínimo de 8 caracteres.</p>
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="confirm-password">Confirmar nova senha</Label>
              <Input
                id="confirm-password"
                type="password"
                autoComplete="new-password"
                required
                minLength={8}
                maxLength={128}
                className="h-11"
                value={confirmPassword}
                onChange={(e) => setConfirmPassword(e.target.value)}
              />
            </div>
            <p aria-live="polite" role="alert" className="min-h-5 text-sm text-destructive">
              {passwordError}
            </p>
            <p aria-live="polite" role="status" className="min-h-5 text-sm text-emerald-700 md:col-span-2">
              {passwordSuccess}
            </p>
            <Button type="submit" className="h-11 w-full" disabled={changing}>
              {changing ? "Alterando..." : "Alterar senha"}
            </Button>
            <p className="text-xs text-muted-foreground">
              Ao trocar a senha, suas outras sessões são encerradas.
            </p>
          </form>
        </CardContent>
      </Card>

      <Card data-testid="reset-account-card" className="md:col-span-1">
        <CardHeader className="space-y-1">
          <CardTitle className="flex items-center gap-2">
            <RotateCcw className="size-4 text-muted-foreground" aria-hidden="true" />
            Resetar conta
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          <p className="text-xs text-muted-foreground">
            Apaga contas, cartões, compras, faturas, lançamentos, entradas futuras, dívidas,
            alertas, conversas e uso do assistente. Mantém seu login, o nome da casa e os
            membros, e recria as categorias padrão.
          </p>
          {!isOwner && (
            <p className="text-xs text-muted-foreground">
              Apenas o dono da casa pode resetar os dados.
            </p>
          )}
          <Button
            variant="destructive"
            className="h-11 w-full"
            onClick={() => setDialog("reset")}
            disabled={!isOwner || busy}
          >
            <RotateCcw className="size-4" aria-hidden="true" />
            Resetar conta
          </Button>
        </CardContent>
      </Card>

      <Card className="md:col-span-1">
        <CardHeader className="space-y-1">
          <CardTitle className="flex items-center gap-2">
            <ShieldAlert className="size-4 text-muted-foreground" aria-hidden="true" />
            Excluir conta
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          <p className="text-xs text-muted-foreground">
            Apaga sua conta permanentemente. Se você for dono(a) da casa, a casa e todos os
            dados dela também serão apagados.
          </p>
          <Button
            variant="destructive"
            className="h-11 w-full"
            onClick={() => setDialog("delete")}
            disabled={busy}
          >
            <Trash2 className="size-4" aria-hidden="true" />
            Excluir minha conta
          </Button>
        </CardContent>
      </Card>

      <p aria-live="polite" role="status" className="min-h-5 text-sm text-emerald-700 md:col-span-2">
        {message}
      </p>
      <p aria-live="polite" role="alert" className="min-h-5 text-sm text-destructive md:col-span-2">
        {error}
      </p>

      <AlertDialog
        open={dialog !== null}
        onOpenChange={(open) => {
          if (!open && !busy) setDialog(null);
        }}
      >
        <AlertDialogContent>
          {dialog === "reset" ? (
            <>
              <AlertDialogHeader>
                <AlertDialogTitle>Resetar conta?</AlertDialogTitle>
                <AlertDialogDescription>
                  Todos os dados financeiros, contas, cartões, categorias personalizadas,
                  alertas, conversas e uso do assistente serão apagados. Seu login, o nome da
                  casa e os membros serão mantidos, e as 11 categorias padrão serão recriadas.
                  Não é possível desfazer.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel disabled={busy}>Cancelar</AlertDialogCancel>
                <AlertDialogAction onClick={resetAccount} disabled={busy}>
                  {busy ? "Resetando..." : "Resetar conta definitivamente"}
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
    </div>
  );
}
