import Link from "next/link";
import {
  Bell,
  ChevronRight,
  Users,
  Landmark,
  CreditCard,
  CalendarClock,
  ReceiptText,
  Sparkles,
  Tags,
  Upload,
  UserCircle,
  type LucideIcon,
} from "lucide-react";
import { PageHeader } from "@/components/shell/page-header";

type HubLink = {
  href: string;
  label: string;
  description: string;
  icon: LucideIcon;
};

const groups: { title: string; links: HubLink[] }[] = [
  {
    title: "Conta e privacidade",
    links: [
      {
        href: "/mais/perfil",
        label: "Perfil",
        description: "Seus dados, senha e conta",
        icon: UserCircle,
      },
      { href: "/mais/casa", label: "Casa", description: "Membros e convite", icon: Users },
      {
        href: "/mais/uso",
        label: "Uso do assistente",
        description: "Chamadas, tokens e custo",
        icon: Sparkles,
      },
    ],
  },
  {
    title: "Gestão financeira",
    links: [
      {
        href: "/mais/importar-ofx",
        label: "Importar extrato",
        description: "Extrato bancário e conciliação",
        icon: Upload,
      },
      {
        href: "/mais/contas",
        label: "Contas bancárias",
        description: "Saldos e contas",
        icon: Landmark,
      },
      {
        href: "/mais/cartoes",
        label: "Cartões de crédito",
        description: "Limites e faturas",
        icon: CreditCard,
      },
      {
        href: "/mais/entradas-futuras",
        label: "Entradas futuras",
        description: "Receitas previstas",
        icon: CalendarClock,
      },
      {
        href: "/mais/dividas",
        label: "Dívidas",
        description: "Saldos, pagamentos e simulação",
        icon: ReceiptText,
      },
      {
        href: "/mais/categorias",
        label: "Categorias",
        description: "Receitas e despesas",
        icon: Tags,
      },
      {
        href: "/mais/alertas",
        label: "Alertas",
        description: "Avisos de saúde financeira",
        icon: Bell,
      },
    ],
  },
];

export default function MaisPage() {
  return (
    <div className="px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <PageHeader
        eyebrow="Central de gestão"
        title="Configurações"
        description="Gerencie sua conta, a casa e a privacidade dos seus dados."
      />
      <div className="space-y-7">
        {groups.map((group, index) => (
          <section
            key={group.title}
            className={index === 1 ? "space-y-3 md:hidden" : "space-y-3"}
          >
            <h2 className="text-eyebrow">{group.title}</h2>
            <ul className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
              {group.links.map(({ href, label, description, icon: Icon }) => (
                <li key={href}>
                  <Link
                    href={href}
                    className="group flex h-full items-center gap-3 rounded-lg border bg-card p-4 shadow-card transition-colors hover:bg-accent dark:shadow-none"
                  >
                    <span className="flex size-11 shrink-0 items-center justify-center rounded-full bg-brand-soft text-brand-text transition-colors group-hover:bg-brand group-hover:text-white">
                      <Icon className="size-5" aria-hidden="true" />
                    </span>
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-sm font-semibold text-foreground">
                        {label}
                      </span>
                      <span className="block truncate text-xs text-muted-foreground">
                        {description}
                      </span>
                    </span>
                    <ChevronRight
                      className="size-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5"
                      aria-hidden="true"
                    />
                  </Link>
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>
    </div>
  );
}
