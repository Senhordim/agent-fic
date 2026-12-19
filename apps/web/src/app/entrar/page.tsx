import Link from "next/link";
import { AuthShell } from "@/components/auth/auth-shell";
import { LoginForm } from "@/components/auth/login-form";

export default function EntrarPage() {
  return (
    <AuthShell title="Bem-vindo de volta!" subtitle="Acesse as finanças da sua família.">
      <LoginForm />
      <p className="mt-5 text-center text-xs text-muted-foreground">
        <Link href="/privacidade" className="text-brand-text underline underline-offset-2">
          Política de privacidade
        </Link>
      </p>
    </AuthShell>
  );
}
