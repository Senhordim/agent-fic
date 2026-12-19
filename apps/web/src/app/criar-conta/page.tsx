import { AuthShell } from "@/components/auth/auth-shell";
import { RegisterForm } from "@/components/auth/register-form";

export default function CriarContaPage() {
  return (
    <AuthShell
      title="Crie sua conta"
      subtitle="Comece a organizar as finanças da sua família."
    >
      <RegisterForm />
    </AuthShell>
  );
}
