import type { Metadata } from "next";
import Link from "next/link";
import { ChevronLeft } from "lucide-react";
import { Logo } from "@/components/brand/logo";
import { ThemeToggle } from "@/components/theme-toggle";

export const metadata: Metadata = {
  title: "Política de Privacidade — Finanças Domésticas",
  description: "Como os dados da sua casa são usados e protegidos no Finanças Domésticas.",
};

export default function PrivacidadePage() {
  return (
    <div className="min-h-dvh bg-background">
      <header className="flex items-center justify-between border-b bg-card/85 px-4 py-3 backdrop-blur md:px-8">
        <Link href="/inicio" aria-label="Agentfic">
          <Logo variant="notag" className="h-9 w-auto" />
        </Link>
        <ThemeToggle />
      </header>
      <main className="mx-auto w-full max-w-2xl px-5 py-8 md:px-8 md:py-12">
      <Link
        href="/entrar"
        className="inline-flex items-center gap-0.5 text-xs text-muted-foreground hover:text-brand-text"
      >
        <ChevronLeft className="size-3.5" aria-hidden="true" /> Voltar
      </Link>
      <article className="mt-4 space-y-6 rounded-lg border bg-card p-6 text-sm leading-relaxed shadow-card dark:shadow-none">
        <header className="space-y-1">
          <h1 className="font-display text-2xl font-bold tracking-[-0.015em] md:text-3xl">Política de Privacidade</h1>
          <p className="text-xs text-muted-foreground">
            Última atualização: dezembro de 2026.
          </p>
        </header>

        <section className="space-y-1">
          <h2 className="font-semibold">Dados que guardamos</h2>
          <p className="text-muted-foreground">
            Para criar sua conta guardamos nome, e-mail e a senha apenas como hash seguro
            (argon2id). Na sua casa guardamos os dados financeiros que você registra:
            categorias, contas, cartões, compras, faturas, lançamentos, transferências,
            entradas futuras, dívidas, alertas, histórico do assistente e o uso agregado do
            modelo (tokens, custo e latência). Não pedimos CPF, senha bancária ou número
            completo de cartão.
          </p>
        </section>

        <section className="space-y-1">
          <h2 className="font-semibold">Cookies e sessão</h2>
          <p className="text-muted-foreground">
            Usamos apenas um cookie de sessão <code>HttpOnly</code>, <code>SameSite=Lax</code>{" "}
            (e <code>Secure</code> em produção) para manter você autenticado. Mutações na API
            são verificadas como same-origin. Não usamos cookies de publicidade nem
            rastreadores de terceiros.
          </p>
        </section>

        <section className="space-y-1">
          <h2 className="font-semibold">Assistente e OpenRouter</h2>
          <p className="text-muted-foreground">
            Quando você conversa com o assistente, as mensagens da conversa e as saídas
            necessárias das ferramentas (dados financeiros consultados) são enviadas a um
            provedor de modelo de linguagem via OpenRouter para gerar a resposta. Os cálculos
            e números vêm de ferramentas determinísticas no nosso servidor; o modelo apenas
            consulta e explica. Preferimos provedores que não coletam nem treinam com os
            dados (<code>data_collection: deny</code>). Não digite senhas, CPF ou dados
            bancários completos no chat. O uso do modelo é registrado para controle de custo
            e limite de mensagens.
          </p>
        </section>

        <section className="space-y-1">
          <h2 className="font-semibold">Seus direitos (LGPD)</h2>
          <p className="text-muted-foreground">
            Você pode acessar e corrigir seus dados pelo próprio aplicativo. Em{" "}
            <strong>Configurações → Casa → Privacidade e dados</strong> é possível baixar uma
            exportação completa dos dados da casa em JSON e excluir a casa (apenas o dono)
            ou excluir a sua conta. A exclusão é definitiva e remove os dados em cascata
            (conta, casa, dados financeiros, conversas e uso do assistente). Para outras
            solicitações relacionadas à LGPD, fale com o responsável pelo serviço.
          </p>
        </section>

        <section className="space-y-1">
          <h2 className="font-semibold">Segurança e retenção</h2>
          <p className="text-muted-foreground">
            O tráfego usa HTTPS; a API fica em rede privada sem IP público; o banco fica em
            região no Brasil (São Paulo). Os logs de operação não registram descrições nem
            valores financeiros. Os dados são mantidos enquanto sua conta existir e apagados
            quando você excluir a conta ou a casa. Você é responsável pelas decisões
            financeiras tomadas com base nas informações do app.
          </p>
        </section>

        <p className="text-xs text-muted-foreground">
          Veja também os{" "}
          <Link href="/entrar" className="underline underline-offset-2">
            termos de uso do serviço
          </Link>{" "}
          ao entrar na sua conta.
        </p>
      </article>
      </main>
    </div>
  );
}
