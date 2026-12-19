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

const links: { href: string; label: string; description: string; icon: LucideIcon }[] = [
  { href: "/mais/perfil", label: "Perfil", description: "Seus dados, senha e conta", icon: UserCircle },
  { href: "/mais/importar-ofx", label: "Importar OFX", description: "Extrato bancário e conciliação", icon: Upload },
  { href: "/mais/casa", label: "Casa", description: "Membros e convite", icon: Users },
  { href: "/mais/alertas", label: "Alertas", description: "Avisos de saúde financeira", icon: Bell },
  { href: "/mais/contas", label: "Contas bancárias", description: "Saldos e contas", icon: Landmark },
  { href: "/mais/cartoes", label: "Cartões de crédito", description: "Limites e faturas", icon: CreditCard },
  { href: "/mais/entradas-futuras", label: "Entradas futuras", description: "Receitas previstas", icon: CalendarClock },
  { href: "/mais/dividas", label: "Dívidas", description: "Saldos e pagamentos", icon: ReceiptText },
  { href: "/mais/categorias", label: "Categorias", description: "Receitas e despesas", icon: Tags },
  { href: "/mais/uso", label: "Uso do assistente", description: "Chamadas, tokens e custo", icon: Sparkles },
];

export default function MaisPage() {
  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8">
      <h1 className="text-lg font-semibold md:text-2xl">Mais</h1>
      <ul className="grid gap-2 md:grid-cols-2 lg:grid-cols-3">
        {links.map(({ href, label, description, icon: Icon }) => (
          <li key={href} className="overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
            <Link href={href} className="flex h-full items-center gap-3 px-4 py-3.5 active:bg-muted md:hover:bg-muted/50">
              <Icon className="size-5 shrink-0 text-muted-foreground" aria-hidden="true" />
              <span className="flex-1">
                <span className="block text-sm font-medium">{label}</span>
                <span className="block text-xs text-muted-foreground">{description}</span>
              </span>
              <ChevronRight className="size-4 text-muted-foreground" aria-hidden="true" />
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}
