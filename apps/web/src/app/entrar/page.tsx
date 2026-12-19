import Link from "next/link";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { LoginForm } from "@/components/auth/login-form";

export default function EntrarPage() {
  return (
    <main className="mx-auto w-full max-w-sm px-4 pt-16">
      <Card>
        <CardHeader>
          <CardTitle>Entrar</CardTitle>
          <CardDescription>Acesse as finanças da sua casa.</CardDescription>
        </CardHeader>
        <CardContent>
          <LoginForm />
        </CardContent>
      </Card>
      <p className="mt-4 text-center text-xs text-muted-foreground">
        <Link href="/privacidade" className="underline underline-offset-2">
          Política de privacidade
        </Link>
      </p>
    </main>
  );
}
