"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import {
  ArrowLeft,
  CalendarClock,
  CreditCard,
  Landmark,
  ReceiptText,
  TrendingDown,
  TrendingUp,
  type LucideIcon,
} from "lucide-react";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import {
  DebtForm,
  FutureIncomeForm,
  PurchaseForm,
  TransactionForm,
  TransferForm,
} from "@/components/quick-add/quick-add-forms";

type Step = "menu" | "expense" | "income" | "purchase" | "transfer" | "future-income" | "debt";

const menuItems: { step: Step; label: string; description: string; icon: LucideIcon }[] = [
  { step: "expense", label: "Despesa", description: "Gasto em conta", icon: TrendingDown },
  { step: "income", label: "Receita", description: "Entrada em conta", icon: TrendingUp },
  { step: "purchase", label: "Compra no cartão", description: "À vista ou parcelada", icon: CreditCard },
  { step: "transfer", label: "Transferência", description: "Entre contas", icon: Landmark },
  { step: "future-income", label: "Entrada futura", description: "Receita prevista", icon: CalendarClock },
  { step: "debt", label: "Dívida", description: "Declarar dívida", icon: ReceiptText },
];

const LAST_STEP_KEY = "fd-last-quick-add-step";

const titles: Record<Exclude<Step, "menu">, string> = {
  expense: "Nova despesa",
  income: "Nova receita",
  purchase: "Compra no cartão",
  transfer: "Transferência",
  "future-income": "Entrada futura",
  debt: "Nova dívida",
};

export function QuickAddSheet({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const router = useRouter();
  const [step, setStep] = useState<Step>("menu");
  const [formKey, setFormKey] = useState(0);
  const [lastStep, setLastStep] = useState<Step | null>(() => {
    if (typeof window === "undefined") return null;
    try {
      const stored = window.localStorage.getItem(LAST_STEP_KEY);
      return stored && menuItems.some((item) => item.step === stored) ? (stored as Step) : null;
    } catch {
      return null;
    }
  });

  const orderedMenu = lastStep
    ? [...menuItems].sort((a, b) => (a.step === lastStep ? -1 : b.step === lastStep ? 1 : 0))
    : menuItems;

  function changeOpen(next: boolean) {
    if (!next) setStep("menu");
    onOpenChange(next);
  }
  function select(next: Step) {
    setFormKey((k) => k + 1);
    setStep(next);
    if (next !== "menu") {
      setLastStep(next);
      try {
        window.localStorage.setItem(LAST_STEP_KEY, next);
      } catch {
        // localStorage indisponível
      }
    }
  }
  function done() {
    setStep("menu");
    onOpenChange(false);
    router.refresh();
  }

  return (
    <Sheet open={open} onOpenChange={changeOpen}>
      <SheetContent
        side="bottom"
        className="mx-auto max-h-[92dvh] w-full max-w-md gap-3 overflow-y-auto rounded-t-2xl px-4 pb-6"
      >
        <SheetHeader className="gap-1 text-left">
          {step !== "menu" && (
            <button
              type="button"
              onClick={() => setStep("menu")}
              className="mb-1 flex w-fit items-center gap-1 py-1 text-xs text-muted-foreground"
            >
              <ArrowLeft className="size-3.5" aria-hidden="true" /> Voltar
            </button>
          )}
          <SheetTitle className="text-base">
            {step === "menu" ? "O que você quer registrar?" : titles[step]}
          </SheetTitle>
          <SheetDescription className="sr-only">Registro rápido</SheetDescription>
        </SheetHeader>

        {step === "menu" ? (
          <ul className="space-y-2 pb-2">
            {orderedMenu.map(({ step: s, label, description, icon: Icon }) => (
              <li key={s}>
                <button
                  type="button"
                  onClick={() => select(s)}
                  className="flex w-full items-center gap-3 rounded-lg border p-3.5 text-left transition-colors hover:bg-accent active:bg-muted"
                >
                  <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-brand-soft text-brand-text">
                    <Icon className="size-5" aria-hidden="true" />
                  </span>
                  <span className="flex-1">
                    <span className="block text-sm font-medium">{label}</span>
                    <span className="block text-xs text-muted-foreground">
                      {description}
                      {lastStep === s ? " · último usado" : ""}
                    </span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        ) : (
          <div key={formKey} className="pb-2">
            {step === "expense" && <TransactionForm kind="expense" onDone={done} />}
            {step === "income" && <TransactionForm kind="income" onDone={done} />}
            {step === "purchase" && <PurchaseForm onDone={done} />}
            {step === "transfer" && <TransferForm onDone={done} />}
            {step === "future-income" && <FutureIncomeForm onDone={done} />}
            {step === "debt" && <DebtForm onDone={done} />}
          </div>
        )}
      </SheetContent>
    </Sheet>
  );
}
