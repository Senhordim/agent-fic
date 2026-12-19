"use client";

import { useEffect, useState, type FormEvent, type ReactNode } from "react";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { ApiError, browserApi } from "@/lib/api";
import { parseBRLToCents, todayISO } from "@/lib/format";
import type { BankAccount, Category, CreditCard } from "@/lib/types";

export const fieldInputCls =
  "h-11 w-full rounded-lg border border-input bg-background px-3 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring";

export function Field({
  label,
  htmlFor,
  children,
}: {
  label: string;
  htmlFor: string;
  children: ReactNode;
}) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={htmlFor}>{label}</Label>
      {children}
    </div>
  );
}

export function NativeSelect({
  id,
  value,
  onChange,
  children,
}: {
  id: string;
  value: string;
  onChange: (value: string) => void;
  children: ReactNode;
}) {
  return (
    <select
      id={id}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className={fieldInputCls}
    >
      {children}
    </select>
  );
}

export function FormFooter({
  error,
  loading,
  label,
  loadingLabel,
}: {
  error: string | null;
  loading: boolean;
  label: string;
  loadingLabel: string;
}) {
  return (
    <>
      <p aria-live="polite" className="min-h-5 text-sm text-destructive">
        {error}
      </p>
      <Button type="submit" className="h-11 w-full" disabled={loading}>
        {loading ? loadingLabel : label}
      </Button>
    </>
  );
}

export function MissingData({ text, href, linkLabel }: { text: string; href: string; linkLabel: string }) {
  return (
    <p className="rounded-lg border border-dashed p-3 text-sm text-muted-foreground">
      {text}{" "}
      <Link href={href} className="underline">
        {linkLabel}
      </Link>
      .
    </p>
  );
}

function errMsg(err: unknown): string {
  return err instanceof ApiError ? err.message : "Não foi possível conectar. Tente novamente.";
}

export interface FormProps {
  onDone: () => void;
}

interface Refs {
  categories: Category[];
  accounts: BankAccount[];
  cards: CreditCard[];
}

function useRefs(kind?: "income" | "expense") {
  const [refs, setRefs] = useState<Refs>({ categories: [], accounts: [], cards: [] });
  const [loaded, setLoaded] = useState(false);
  useEffect(() => {
    let alive = true;
    (async () => {
      try {
        const q = kind ? `?kind=${kind}` : "";
        const [cats, accs, cards] = await Promise.all([
          browserApi<{ items: Category[] }>(`/v1/categories${q}`),
          browserApi<{ items: BankAccount[] }>("/v1/bank-accounts"),
          browserApi<{ items: CreditCard[] }>("/v1/credit-cards"),
        ]);
        if (alive) setRefs({ categories: cats.items, accounts: accs.items, cards: cards.items });
      } catch {
        // listas vazias; os formulários mostram "cadastre primeiro"
      } finally {
        if (alive) setLoaded(true);
      }
    })();
    return () => {
      alive = false;
    };
  }, [kind]);
  return { refs, loaded };
}

function CategoryOptions({ items }: { items: Category[] }) {
  return (
    <>
      {items.map((c) => (
        <option key={c.id} value={c.id}>
          {c.name}
        </option>
      ))}
    </>
  );
}

function AccountOptions({ items }: { items: BankAccount[] }) {
  return (
    <>
      {items.map((a) => (
        <option key={a.id} value={a.id}>
          {a.name}
        </option>
      ))}
    </>
  );
}

export function TransactionForm({ kind, onDone }: FormProps & { kind: "income" | "expense" }) {
  const { refs, loaded } = useRefs(kind);
  const [amount, setAmount] = useState("");
  const [date, setDate] = useState(todayISO());
  const [description, setDescription] = useState("");
  const [categoryId, setCategoryId] = useState("");
  const [accountId, setAccountId] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const selectedCategoryId = categoryId || refs.categories[0]?.id || "";
  const selectedAccountId = accountId || refs.accounts[0]?.id || "";

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const cents = parseBRLToCents(amount);
    if (cents === null || cents <= 0) {
      setError("Informe um valor válido maior que zero.");
      return;
    }
    if (!description.trim()) {
      setError("Informe uma descrição.");
      return;
    }
    if (!selectedCategoryId) {
      setError("Selecione uma categoria.");
      return;
    }
    if (!selectedAccountId) {
      setError("Selecione uma conta.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await browserApi("/v1/transactions", {
        method: "POST",
        body: JSON.stringify({
          kind,
          amount_cents: cents,
          occurred_on: date,
          description: description.trim(),
          category_id: selectedCategoryId,
          bank_account_id: selectedAccountId,
        }),
      });
      onDone();
    } catch (err) {
      setError(errMsg(err));
      setLoading(false);
    }
  }

  if (loaded && (!refs.accounts.length || !refs.categories.length)) {
    return refs.accounts.length === 0 ? (
      <MissingData text="Você ainda não tem conta." href="/mais/contas" linkLabel="Cadastrar conta" />
    ) : (
      <MissingData text="Você ainda não tem categoria." href="/mais/categorias" linkLabel="Cadastrar categoria" />
    );
  }

  const isExpense = kind === "expense";
  return (
    <form onSubmit={onSubmit} className="space-y-3">
      <Field label="Valor" htmlFor="tx-amount">
        <Input id="tx-amount" inputMode="decimal" placeholder="0,00" className="h-11" value={amount} onChange={(e) => setAmount(e.target.value)} />
      </Field>
      <Field label="Data" htmlFor="tx-date">
        <Input id="tx-date" type="date" className="h-11" value={date} onChange={(e) => setDate(e.target.value)} />
      </Field>
      <Field label="Descrição" htmlFor="tx-description">
        <Input id="tx-description" maxLength={120} className="h-11" value={description} onChange={(e) => setDescription(e.target.value)} />
      </Field>
      <Field label="Categoria" htmlFor="tx-category">
        <NativeSelect id="tx-category" value={selectedCategoryId} onChange={setCategoryId}>
          <CategoryOptions items={refs.categories} />
        </NativeSelect>
      </Field>
      <Field label="Conta" htmlFor="tx-account">
        <NativeSelect id="tx-account" value={selectedAccountId} onChange={setAccountId}>
          <AccountOptions items={refs.accounts} />
        </NativeSelect>
      </Field>
      <FormFooter error={error} loading={loading} label={isExpense ? "Salvar despesa" : "Salvar receita"} loadingLabel="Salvando..." />
    </form>
  );
}

export function PurchaseForm({ onDone }: FormProps) {
  const { refs, loaded } = useRefs("expense");
  const [cardId, setCardId] = useState("");
  const [description, setDescription] = useState("");
  const [amount, setAmount] = useState("");
  const [installments, setInstallments] = useState("1");
  const [date, setDate] = useState(todayISO());
  const [categoryId, setCategoryId] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const selectedCardId = cardId || refs.cards[0]?.id || "";
  const selectedCategoryId = categoryId || refs.categories[0]?.id || "";

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const cents = parseBRLToCents(amount);
    const n = Number(installments);
    if (cents === null || cents <= 0) {
      setError("Informe um valor válido maior que zero.");
      return;
    }
    if (!Number.isInteger(n) || n < 1 || n > 60) {
      setError("Número de parcelas deve estar entre 1 e 60.");
      return;
    }
    if (cents < n) {
      setError("O valor total deve ser pelo menos o número de parcelas.");
      return;
    }
    if (!description.trim()) {
      setError("Informe uma descrição.");
      return;
    }
    if (!selectedCardId) {
      setError("Selecione um cartão.");
      return;
    }
    if (!selectedCategoryId) {
      setError("Selecione uma categoria.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await browserApi("/v1/purchases", {
        method: "POST",
        body: JSON.stringify({
          credit_card_id: selectedCardId,
          description: description.trim(),
          category_id: selectedCategoryId,
          total_amount_cents: cents,
          installments_count: n,
          purchase_date: date,
        }),
      });
      onDone();
    } catch (err) {
      setError(errMsg(err));
      setLoading(false);
    }
  }

  if (loaded && !refs.cards.length) {
    return <MissingData text="Você ainda não tem cartão." href="/mais/cartoes" linkLabel="Cadastrar cartão" />;
  }
  return (
    <form onSubmit={onSubmit} className="space-y-3">
      <Field label="Cartão" htmlFor="pur-card">
        <NativeSelect id="pur-card" value={selectedCardId} onChange={setCardId}>
          {refs.cards.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </NativeSelect>
      </Field>
      <Field label="Descrição" htmlFor="pur-description">
        <Input id="pur-description" maxLength={120} className="h-11" value={description} onChange={(e) => setDescription(e.target.value)} />
      </Field>
      <div className="grid grid-cols-2 gap-3">
        <Field label="Valor total" htmlFor="pur-amount">
          <Input id="pur-amount" inputMode="decimal" placeholder="0,00" className="h-11" value={amount} onChange={(e) => setAmount(e.target.value)} />
        </Field>
        <Field label="Parcelas" htmlFor="pur-installments">
          <Input id="pur-installments" type="number" min={1} max={60} inputMode="numeric" className="h-11" value={installments} onChange={(e) => setInstallments(e.target.value)} />
        </Field>
      </div>
      <Field label="Data da compra" htmlFor="pur-date">
        <Input id="pur-date" type="date" className="h-11" value={date} onChange={(e) => setDate(e.target.value)} />
      </Field>
      <Field label="Categoria" htmlFor="pur-category">
        <NativeSelect id="pur-category" value={selectedCategoryId} onChange={setCategoryId}>
          <CategoryOptions items={refs.categories} />
        </NativeSelect>
      </Field>
      <FormFooter error={error} loading={loading} label="Salvar compra" loadingLabel="Salvando..." />
    </form>
  );
}

export function TransferForm({ onDone }: FormProps) {
  const { refs, loaded } = useRefs();
  const [fromId, setFromId] = useState("");
  const [toId, setToId] = useState("");
  const [amount, setAmount] = useState("");
  const [date, setDate] = useState(todayISO());
  const [description, setDescription] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const selectedFromId = fromId || refs.accounts[0]?.id || "";
  const selectedToId = toId || refs.accounts[1]?.id || "";

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const cents = parseBRLToCents(amount);
    if (cents === null || cents <= 0) {
      setError("Informe um valor válido maior que zero.");
      return;
    }
    if (!selectedFromId || !selectedToId) {
      setError("Selecione as contas.");
      return;
    }
    if (selectedFromId === selectedToId) {
      setError("As contas de origem e destino devem ser diferentes.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await browserApi("/v1/transfers", {
        method: "POST",
        body: JSON.stringify({
          from_account_id: selectedFromId,
          to_account_id: selectedToId,
          amount_cents: cents,
          occurred_on: date,
          description: description.trim(),
        }),
      });
      onDone();
    } catch (err) {
      setError(errMsg(err));
      setLoading(false);
    }
  }

  if (loaded && refs.accounts.length < 2) {
    return <MissingData text="Você precisa de pelo menos duas contas." href="/mais/contas" linkLabel="Cadastrar conta" />;
  }
  return (
    <form onSubmit={onSubmit} className="space-y-3">
      <Field label="De" htmlFor="tr-from">
        <NativeSelect id="tr-from" value={selectedFromId} onChange={setFromId}>
          <AccountOptions items={refs.accounts} />
        </NativeSelect>
      </Field>
      <Field label="Para" htmlFor="tr-to">
        <NativeSelect id="tr-to" value={selectedToId} onChange={setToId}>
          <AccountOptions items={refs.accounts} />
        </NativeSelect>
      </Field>
      <Field label="Valor" htmlFor="tr-amount">
        <Input id="tr-amount" inputMode="decimal" placeholder="0,00" className="h-11" value={amount} onChange={(e) => setAmount(e.target.value)} />
      </Field>
      <Field label="Data" htmlFor="tr-date">
        <Input id="tr-date" type="date" className="h-11" value={date} onChange={(e) => setDate(e.target.value)} />
      </Field>
      <Field label="Descrição (opcional)" htmlFor="tr-description">
        <Input id="tr-description" maxLength={120} className="h-11" value={description} onChange={(e) => setDescription(e.target.value)} />
      </Field>
      <FormFooter error={error} loading={loading} label="Salvar transferência" loadingLabel="Salvando..." />
    </form>
  );
}

export function FutureIncomeForm({ onDone }: FormProps) {
  const { refs, loaded } = useRefs("income");
  const [description, setDescription] = useState("");
  const [amount, setAmount] = useState("");
  const [date, setDate] = useState(todayISO());
  const [categoryId, setCategoryId] = useState("");
  const [recurrence, setRecurrence] = useState("once");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const selectedCategoryId = categoryId || refs.categories[0]?.id || "";

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const cents = parseBRLToCents(amount);
    if (cents === null || cents <= 0) {
      setError("Informe um valor válido maior que zero.");
      return;
    }
    if (!description.trim()) {
      setError("Informe uma descrição.");
      return;
    }
    if (!selectedCategoryId) {
      setError("Selecione uma categoria.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await browserApi("/v1/future-incomes", {
        method: "POST",
        body: JSON.stringify({
          description: description.trim(),
          amount_cents: cents,
          expected_on: date,
          category_id: selectedCategoryId,
          recurrence,
        }),
      });
      onDone();
    } catch (err) {
      setError(errMsg(err));
      setLoading(false);
    }
  }

  if (loaded && !refs.categories.length) {
    return <MissingData text="Você ainda não tem categoria de receita." href="/mais/categorias" linkLabel="Cadastrar categoria" />;
  }
  return (
    <form onSubmit={onSubmit} className="space-y-3">
      <Field label="Descrição" htmlFor="fi-description">
        <Input id="fi-description" maxLength={120} className="h-11" value={description} onChange={(e) => setDescription(e.target.value)} />
      </Field>
      <Field label="Valor" htmlFor="fi-amount">
        <Input id="fi-amount" inputMode="decimal" placeholder="0,00" className="h-11" value={amount} onChange={(e) => setAmount(e.target.value)} />
      </Field>
      <Field label="Data prevista" htmlFor="fi-date">
        <Input id="fi-date" type="date" className="h-11" value={date} onChange={(e) => setDate(e.target.value)} />
      </Field>
      <Field label="Categoria" htmlFor="fi-category">
        <NativeSelect id="fi-category" value={selectedCategoryId} onChange={setCategoryId}>
          <CategoryOptions items={refs.categories} />
        </NativeSelect>
      </Field>
      <Field label="Recorrência" htmlFor="fi-recurrence">
        <NativeSelect id="fi-recurrence" value={recurrence} onChange={setRecurrence}>
          <option value="once">Uma vez</option>
          <option value="monthly">Mensal</option>
        </NativeSelect>
      </Field>
      <FormFooter error={error} loading={loading} label="Salvar entrada futura" loadingLabel="Salvando..." />
    </form>
  );
}

export function DebtForm({ onDone }: FormProps) {
  const [name, setName] = useState("");
  const [creditor, setCreditor] = useState("");
  const [kind, setKind] = useState("loan");
  const [balance, setBalance] = useState("");
  const [rate, setRate] = useState("");
  const [installment, setInstallment] = useState("");
  const [remaining, setRemaining] = useState("");
  const [dueDay, setDueDay] = useState("");
  const [notes, setNotes] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!name.trim()) {
      setError("Informe um nome para a dívida.");
      return;
    }
    const balanceCents = parseBRLToCents(balance);
    if (balanceCents === null || balanceCents < 0) {
      setError("Informe um saldo devedor válido.");
      return;
    }
    const body: Record<string, unknown> = {
      name: name.trim(),
      creditor: creditor.trim(),
      kind,
      outstanding_balance_cents: balanceCents,
      notes: notes.trim(),
    };
    if (rate.trim() !== "") {
      const v = Number(rate.replace(",", "."));
      if (!Number.isFinite(v) || v < 0) {
        setError("Informe uma taxa de juros mensal válida (%).");
        return;
      }
      body.interest_rate_monthly_bps = Math.round(v * 100);
    }
    if (installment.trim() !== "") {
      const c = parseBRLToCents(installment);
      if (c === null || c <= 0) {
        setError("Informe um valor de parcela válido.");
        return;
      }
      body.installment_amount_cents = c;
    }
    if (remaining.trim() !== "") {
      const n = Number(remaining);
      if (!Number.isInteger(n) || n < 0) {
        setError("Informe um número de parcelas restantes válido.");
        return;
      }
      body.installments_remaining = n;
    }
    if (dueDay.trim() !== "") {
      const d = Number(dueDay);
      if (!Number.isInteger(d) || d < 1 || d > 28) {
        setError("Dia de vencimento deve estar entre 1 e 28.");
        return;
      }
      body.due_day = d;
    }
    setLoading(true);
    setError(null);
    try {
      await browserApi("/v1/debts", { method: "POST", body: JSON.stringify(body) });
      onDone();
    } catch (err) {
      setError(errMsg(err));
      setLoading(false);
    }
  }

  return (
    <form onSubmit={onSubmit} className="space-y-3">
      <Field label="Nome" htmlFor="debt-name">
        <Input id="debt-name" maxLength={80} className="h-11" value={name} onChange={(e) => setName(e.target.value)} />
      </Field>
      <Field label="Credor (opcional)" htmlFor="debt-creditor">
        <Input id="debt-creditor" maxLength={80} className="h-11" value={creditor} onChange={(e) => setCreditor(e.target.value)} />
      </Field>
      <Field label="Tipo" htmlFor="debt-kind">
        <NativeSelect id="debt-kind" value={kind} onChange={setKind}>
          <option value="loan">Empréstimo</option>
          <option value="financing">Financiamento</option>
          <option value="personal">Pessoal</option>
          <option value="revolving">Rotativo</option>
          <option value="other">Outro</option>
        </NativeSelect>
      </Field>
      <Field label="Saldo devedor" htmlFor="debt-balance">
        <Input id="debt-balance" inputMode="decimal" placeholder="0,00" className="h-11" value={balance} onChange={(e) => setBalance(e.target.value)} />
      </Field>
      <div className="grid grid-cols-2 gap-3">
        <Field label="Juros % ao mês (opcional)" htmlFor="debt-rate">
          <Input id="debt-rate" inputMode="decimal" placeholder="ex.: 2,5" className="h-11" value={rate} onChange={(e) => setRate(e.target.value)} />
        </Field>
        <Field label="Parcela (opcional)" htmlFor="debt-installment">
          <Input id="debt-installment" inputMode="decimal" placeholder="0,00" className="h-11" value={installment} onChange={(e) => setInstallment(e.target.value)} />
        </Field>
      </div>
      <div className="grid grid-cols-2 gap-3">
        <Field label="Parcelas restantes (opcional)" htmlFor="debt-remaining">
          <Input id="debt-remaining" type="number" min={0} inputMode="numeric" className="h-11" value={remaining} onChange={(e) => setRemaining(e.target.value)} />
        </Field>
        <Field label="Dia vencimento (opcional)" htmlFor="debt-due-day">
          <Input id="debt-due-day" type="number" min={1} max={28} inputMode="numeric" className="h-11" value={dueDay} onChange={(e) => setDueDay(e.target.value)} />
        </Field>
      </div>
      <Field label="Observações (opcional)" htmlFor="debt-notes">
        <Textarea id="debt-notes" maxLength={500} value={notes} onChange={(e) => setNotes(e.target.value)} />
      </Field>
      <FormFooter error={error} loading={loading} label="Salvar dívida" loadingLabel="Salvando..." />
    </form>
  );
}
