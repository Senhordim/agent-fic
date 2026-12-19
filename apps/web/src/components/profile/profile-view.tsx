"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Eye, EyeOff, KeyRound, RotateCcw, ShieldAlert, Trash2, UserCircle } from "lucide-react";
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
import { PageHeader } from "@/components/shell/page-header";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ApiError, browserApi } from "@/lib/api";
import { formatDateBR } from "@/lib/format";
import type { MeResponse, User } from "@/lib/types";

type DangerAction = "reset" | "delete" | null;

function passwordStrength(password: string): { score: number; label: string } {
  if (!password) return { score: 0, label: "" };
  let points = 0;
  if (password.length >= 8) points++;
  if (password.length >= 12) points++;
  if (/[a-z]/.test(password) && /[A-Z]/.test(password)) points++;
  if (/\d/.test(password)) points++;
  if (/[^A-Za-z0-9]/.test(password)) points++;
  const labels = ["Muito fraca", "Fraca", "Razoável", "Boa", "Forte"];
  const idx = Math.max(0, Math.min(4, points - 1));
  return { score: idx + 1, label: labels[idx] };
}

function PasswordField({
  id,
  label,
  value,
  onChange,
  autoComplete,
  minLength,
  maxLength,
  strengthMeter = false,
}: {
  id: string;
  label: string;
  value: string;
  onChange: (value: string) => void;
  autoComplete: string;
  minLength?: number;
  maxLength?: number;
  strengthMeter?: boolean;
}) {
  const [visible, setVisible] = useState(false);
  const strength = strengthMeter ? passwordStrength(value) : null;
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{label}</Label>
      <div className="relative">
        <Input
          id={id}
          type={visible ? "text" : "password"}
          autoComplete={autoComplete}
          required
          minLength={minLength}
          maxLength={maxLength}
          className="h-11 pr-11"
          value={value}
          onChange={(e) => onChange(e.target.value)}
        />
        <button
          type="button"
          onClick={() => setVisible((v) => !v)}
          aria-label={visible ? "Ocultar senha" : "Mostrar senha"}
          title={visible ? "Ocultar senha" : "Mostrar senha"}
          className="absolute top-0 right-0 flex size-11 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
        >
          {visible ? (
            <EyeOff className="size-4" aria-hidden="true" />
          ) : (
            <Eye className="size-4" aria-hidden="true" />
          )}
        </button>
      </div>
      {strength && value && (
        <div className="space-y-1" data-testid="password-strength">
          <div className="flex gap-1" aria-hidden="true">
            {[1, 2, 3, 4].map((i) => (
              <span
                key={i}
                className={`h-1.5 flex-1 rounded-full ${
                  i <= strength.score
                    ? strength.score <= 1
                      ? "bg-destructive"
                      : strength.score === 2
                        ? "bg-amber"
                        : "bg-brand"
                    : "bg-muted"
                }`}
              />
            ))}
          </div>
          <p className="text-xs text-muted-foreground">
            Força da senha: <span className="font-medium text-foreground">{strength.label}</span>
          </p>
        </div>
      )}
    </div>
  );
}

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
  const [confirmText, setConfirmText] = useState("");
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
    <div className="space-y-4 px-4 py-5 md:grid md:grid-cols-2 md:items-start md:gap-4 md:space-y-0 md:px-6 md:py-8 lg:px-8">
      <PageHeader
        className="md:col-span-2"
        eyebrow="Conta"
        title="Perfil"
        description="Seus dados, senha e opções da conta."
      />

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
              Configurações → Casa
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
            <PasswordField
              id="current-password"
              label="Senha atual"
              value={currentPassword}
              onChange={setCurrentPassword}
              autoComplete="current-password"
            />
            <PasswordField
              id="new-password"
              label="Nova senha"
              value={newPassword}
              onChange={setNewPassword}
              autoComplete="new-password"
              minLength={8}
              maxLength={128}
              strengthMeter
            />
            <p className="text-xs text-muted-foreground">Mínimo de 8 caracteres.</p>
            <PasswordField
              id="confirm-password"
              label="Confirmar nova senha"
              value={confirmPassword}
              onChange={setConfirmPassword}
              autoComplete="new-password"
              minLength={8}
              maxLength={128}
            />
            <p aria-live="polite" role="alert" className="min-h-5 text-sm text-destructive">
              {passwordError}
            </p>
            <p aria-live="polite" role="status" className="min-h-5 text-sm text-brand-text md:col-span-2">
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

      <section
        data-testid="danger-zone"
        className="space-y-3 rounded-lg border border-destructive/30 bg-destructive/5 p-4 md:col-span-2"
      >
        <div className="space-y-1">
          <h2 className="font-display text-base font-bold text-destructive">Zona de perigo</h2>
          <p className="text-xs text-muted-foreground">
            Ações irreversíveis sobre os dados da casa e da sua conta.
          </p>
        </div>
        <div className="grid gap-4 md:grid-cols-2">
      <Card data-testid="reset-account-card" className="h-full">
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
            onClick={() => {
              setConfirmText("");
              setDialog("reset");
            }}
            disabled={!isOwner || busy}
          >
            <RotateCcw className="size-4" aria-hidden="true" />
            Resetar conta
          </Button>
        </CardContent>
      </Card>

      <Card className="h-full">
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
            onClick={() => {
              setConfirmText("");
              setDialog("delete");
            }}
            disabled={busy}
          >
            <Trash2 className="size-4" aria-hidden="true" />
            Excluir minha conta
          </Button>
        </CardContent>
      </Card>

        </div>
      </section>

      <p aria-live="polite" role="status" className="min-h-5 text-sm text-brand-text md:col-span-2">
        {message}
      </p>
      <p aria-live="polite" role="alert" className="min-h-5 text-sm text-destructive md:col-span-2">
        {error}
      </p>

      <AlertDialog
        open={dialog !== null}
        onOpenChange={(open) => {
          if (!open && !busy) {
            setDialog(null);
            setConfirmText("");
          }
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
                            <div className="space-y-1.5 py-2">
                <Label htmlFor="danger-confirm">
                  Digite o nome da casa para confirmar:{" "}
                  <strong className="text-foreground">{household?.name}</strong>
                </Label>
                <Input
                  id="danger-confirm"
                  value={confirmText}
                  onChange={(e) => setConfirmText(e.target.value)}
                  autoComplete="off"
                  className="h-11"
                  placeholder={household?.name ?? ""}
                />
              </div>
              <AlertDialogFooter>
                <AlertDialogCancel disabled={busy}>Cancelar</AlertDialogCancel>
                <AlertDialogAction
                  onClick={resetAccount}
                  disabled={
                    busy ||
                    confirmText.trim().toLowerCase() !== (household?.name ?? "").trim().toLowerCase()
                  }
                >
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
                            <div className="space-y-1.5 py-2">
                <Label htmlFor="danger-confirm">
                  Digite o nome da casa para confirmar:{" "}
                  <strong className="text-foreground">{household?.name}</strong>
                </Label>
                <Input
                  id="danger-confirm"
                  value={confirmText}
                  onChange={(e) => setConfirmText(e.target.value)}
                  autoComplete="off"
                  className="h-11"
                  placeholder={household?.name ?? ""}
                />
              </div>
              <AlertDialogFooter>
                <AlertDialogCancel disabled={busy}>Cancelar</AlertDialogCancel>
                <AlertDialogAction
                  onClick={deleteAccount}
                  disabled={
                    busy ||
                    confirmText.trim().toLowerCase() !== (household?.name ?? "").trim().toLowerCase()
                  }
                >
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
