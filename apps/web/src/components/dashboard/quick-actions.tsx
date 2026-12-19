import Link from "next/link";
import { CalendarClock, Sparkles, Upload } from "lucide-react";
import { buttonVariants } from "@/components/ui/button";

const actions = [
  {
    label: "Importar extrato",
    icon: Upload,
    href: "/mais/importar-ofx",
  },
  {
    label: "Simular quitação",
    icon: CalendarClock,
    href: "/mais/dividas/simulacao",
  },
  {
    label: "Falar com agente",
    icon: Sparkles,
    href: "/agente",
  },
];

export function QuickActions() {
  return (
    <section aria-labelledby="quick-actions-title" data-testid="quick-actions" className="min-w-0">
      <h2 id="quick-actions-title" className="sr-only">
        Ações rápidas
      </h2>
      <ul className="flex flex-wrap gap-2">
        {actions.map(({ label, icon: Icon, href }) => (
          <li key={label}>
            <Link
              href={href}
              className={buttonVariants({ variant: "secondary", size: "default", className: "min-w-0" })}
            >
              <Icon className="size-4" aria-hidden="true" />
              {label}
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}
