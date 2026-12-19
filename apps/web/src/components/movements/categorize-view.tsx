"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { CheckCircle2, Sparkles } from "lucide-react";
import { Button } from "@/components/ui/button";
import { dispatchToast } from "@/components/ui/toast";
import { formatBRL, formatDateBR } from "@/lib/format";
import { parseMovementDescription } from "@/lib/movement-display";
import type { Category, Movement } from "@/lib/types";

type Row = {
  movement: Movement;
  categoryId: string;
  suggested: boolean;
};

export function CategorizeView({
  movements,
  categories,
}: {
  movements: Movement[];
  categories: Category[];
}) {
  const router = useRouter();
  const [rows, setRows] = useState<Row[]>(() =>
    movements.map((movement) => ({ movement, categoryId: "", suggested: false })),
  );
  const [suggesting, setSuggesting] = useState(movements.length > 0);
  const [suggestError, setSuggestError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const [savedCount, setSavedCount] = useState(0);

  useEffect(() => {
    if (movements.length === 0) return;
    let alive = true;
    async function run() {
      try {
        const res = await fetch("/api/categorize", {
          method: "POST",
          headers: { "content-type": "application/json" },
          body: JSON.stringify({
            entries: movements.map((m) => ({
              id: `${m.entry_type}:${m.id}`,
              kind: m.kind,
              description: m.description,
            })),
          }),
        });
        const data = (await res.json()) as {
          suggestions?: { fitid: string; category_id: string }[];
          error?: { message?: string } | string;
        };
        if (!res.ok) {
          const message =
            typeof data.error === "string"
              ? data.error
              : data.error?.message ?? "Não foi possível sugerir categorias com IA agora.";
          throw new Error(message);
        }
        const byKey = new Map((data.suggestions ?? []).map((s) => [s.fitid, s.category_id]));
        if (!alive) return;
        setRows((prev) =>
          prev.map((row) => {
            const key = `${row.movement.entry_type}:${row.movement.id}`;
            const categoryId = byKey.get(key);
            return categoryId ? { ...row, categoryId, suggested: true } : row;
          }),
        );
        if (typeof data.error === "string") setSuggestError(data.error);
      } catch (err) {
        if (alive) {
          setSuggestError(
            err instanceof Error
              ? err.message
              : "Não foi possível sugerir categorias com IA agora. Escolha manualmente.",
          );
        }
      } finally {
        if (alive) setSuggesting(false);
      }
    }
    run();
    return () => {
      alive = false;
    };
  }, [movements]);

  function updateRow(key: string, categoryId: string) {
    setRows((prev) =>
      prev.map((row) =>
        `${row.movement.entry_type}:${row.movement.id}` === key
          ? { ...row, categoryId, suggested: false }
          : row,
      ),
    );
  }

  async function save() {
    const selected = rows.filter((r) => r.categoryId);
    if (selected.length === 0) {
      setSaveError("Escolha ao menos uma categoria para salvar.");
      return;
    }
    setSaving(true);
    setSaveError(null);
    const failed: Row[] = [];
    let saved = 0;
    for (const row of selected) {
      const base =
        row.movement.entry_type === "purchase"
          ? `/api/v1/purchases/${row.movement.id}`
          : `/api/v1/transactions/${row.movement.id}`;
      try {
        const res = await fetch(base, {
          method: "PATCH",
          headers: { "content-type": "application/json" },
          body: JSON.stringify({ category_id: row.categoryId }),
        });
        if (!res.ok) {
          const data = (await res.json().catch(() => ({}))) as {
            error?: { message?: string };
          };
          throw new Error(data.error?.message ?? "Falha ao salvar categoria.");
        }
        saved++;
      } catch {
        failed.push(row);
      }
    }
    if (saved > 0) {
      dispatchToast({
        variant: "success",
        title: `${saved} ${saved === 1 ? "lançamento categorizado" : "lançamentos categorizados"}.`,
      });
      setSavedCount((prev) => prev + saved);
    }
    if (failed.length > 0) {
      setSaveError(
        `Não foi possível salvar ${failed.length} ${failed.length === 1 ? "lançamento" : "lançamentos"}. Tente novamente.`,
      );
      setRows(failed);
    } else {
      setRows([]);
    }
    setSaving(false);
    router.refresh();
  }

  if (rows.length === 0) {
    return (
      <div className="rounded-lg border border-dashed bg-card p-6 text-center">
        <CheckCircle2 className="mx-auto size-8 text-brand" aria-hidden="true" />
        <p className="mt-2 text-sm font-semibold">
          {savedCount > 0
            ? `${savedCount} ${savedCount === 1 ? "lançamento categorizado" : "lançamentos categorizados"}.`
            : "Nenhum movimento sem categoria neste mês."}
        </p>
        <p className="mt-1 text-xs text-muted-foreground">
          Os alertas e relatórios já usam as categorias atualizadas.
        </p>
        <div className="mt-4 flex flex-wrap justify-center gap-2">
          <Link
            href="/movimentos"
            className="inline-flex h-11 items-center justify-center rounded-md bg-brand-gradient px-5 text-sm font-bold text-white"
          >
            Ver movimentos
          </Link>
          <Link
            href="/inicio"
            className="inline-flex h-11 items-center justify-center rounded-md border-[1.5px] border-foreground px-5 text-sm font-semibold"
          >
            Voltar ao início
          </Link>
        </div>
      </div>
    );
  }

  const selectedCount = rows.filter((r) => r.categoryId).length;

  return (
    <div className="space-y-4">
      <div className="flex min-w-0 flex-wrap items-center justify-between gap-3 rounded-lg border bg-card p-4 shadow-card dark:shadow-none">
        <div className="min-w-0">
          <p className="text-sm font-semibold">
            {rows.length} {rows.length === 1 ? "movimento sem categoria" : "movimentos sem categoria"}
          </p>
          <p className="text-xs text-muted-foreground">
            Revise as sugestões da IA e confirme. Você pode trocar qualquer categoria antes de salvar.
          </p>
        </div>
        <Button variant="brand" onClick={save} disabled={saving || selectedCount === 0}>
          {saving
            ? "Salvando..."
            : `Salvar ${selectedCount} ${selectedCount === 1 ? "categoria" : "categorias"}`}
        </Button>
      </div>

      {suggesting && (
        <p className="flex items-center gap-2 text-xs font-medium text-brand-text">
          <Sparkles className="size-4 animate-pulse" aria-hidden="true" />
          Sugerindo categorias com IA...
        </p>
      )}
      {suggestError && (
        <p role="alert" className="rounded-md bg-amber-soft px-3 py-2 text-xs text-amber-foreground">
          {suggestError}
        </p>
      )}
      {saveError && (
        <p role="alert" className="rounded-md bg-destructive/10 px-3 py-2 text-xs text-destructive">
          {saveError}
        </p>
      )}

      <ul className="space-y-3">
        {rows.map((row) => {
          const m = row.movement;
          const parsed = parseMovementDescription(m.description);
          const key = `${m.entry_type}:${m.id}`;
          const kindCategories = categories.filter((c) => c.kind === m.kind);
          const selectId = `cat-${key.replace(/[^a-zA-Z0-9_-]/g, "-")}`;
          return (
            <li
              key={key}
              className="min-w-0 space-y-3 rounded-lg border bg-card p-4 shadow-card dark:shadow-none"
            >
              <div className="flex min-w-0 items-start justify-between gap-3">
                <div className="min-w-0">
                  <p className="break-words text-sm font-semibold">{parsed.title}</p>
                  <p className="break-words text-xs text-muted-foreground">
                    {[parsed.subtitle, formatDateBR(m.occurred_on)].filter(Boolean).join(" · ")}
                  </p>
                  <p className="mt-1 break-words text-[11px] text-muted-foreground">
                    Categoria atual: {m.category?.name ?? "Sem categoria"}
                  </p>
                </div>
                <span
                  className={
                    m.kind === "income"
                      ? "shrink-0 text-sm font-semibold tabular-nums whitespace-nowrap text-brand-text"
                      : "shrink-0 text-sm font-semibold tabular-nums whitespace-nowrap text-destructive"
                  }
                >
                  {m.kind === "income" ? "+ " : "- "}
                  {formatBRL(m.amount_cents)}
                </span>
              </div>

              <div className="space-y-1.5">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <label htmlFor={selectId} className="text-xs font-medium">
                    Nova categoria
                  </label>
                  {row.suggested && (
                    <span className="inline-flex items-center gap-1 rounded-full bg-brand-soft px-2 py-0.5 text-[10px] font-semibold text-brand-text">
                      <Sparkles className="size-3" aria-hidden="true" /> Sugestão da IA
                    </span>
                  )}
                </div>
                <select
                  id={selectId}
                  value={row.categoryId}
                  onChange={(e) => updateRow(key, e.target.value)}
                  className="h-11 w-full rounded-md border border-input bg-muted px-3 text-base outline-none focus-visible:ring-2 focus-visible:ring-ring md:text-sm dark:bg-card"
                >
                  <option value="">Selecione uma categoria</option>
                  {kindCategories.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name}
                    </option>
                  ))}
                </select>
              </div>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
