"use client";

import { useEffect, useRef, useState } from "react";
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
  remember: boolean;
};

type SuggestionResponse = {
  suggestions?: { fitid: string; category_id: string }[];
  error?: { message?: string } | string;
};

function rowKey(m: Movement): string {
  return `${m.entry_type}:${m.id}`;
}

async function requestSuggestions(movements: Movement[]): Promise<SuggestionResponse> {
  const res = await fetch("/api/categorize", {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({
      entries: movements.map((m) => ({
        id: rowKey(m),
        kind: m.kind,
        description: m.description,
      })),
    }),
  });
  const data = (await res.json().catch(() => ({}))) as SuggestionResponse;
  if (!res.ok) {
    const message =
      typeof data.error === "string"
        ? data.error
        : data.error?.message ?? "Não foi possível sugerir categorias com IA agora.";
    throw new Error(message);
  }
  return data;
}

async function patchCategory(row: Row): Promise<void> {
  const base =
    row.movement.entry_type === "purchase"
      ? `/api/v1/purchases/${row.movement.id}`
      : `/api/v1/transactions/${row.movement.id}`;
  const res = await fetch(base, {
    method: "PATCH",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ category_id: row.categoryId }),
  });
  if (!res.ok) {
    const data = (await res.json().catch(() => ({}))) as { error?: { message?: string } };
    throw new Error(data.error?.message ?? "Falha ao salvar categoria.");
  }
}

async function saveRememberRule(row: Row): Promise<void> {
  const res = await fetch("/api/v1/category-rules", {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({
      description: row.movement.description,
      kind: row.movement.kind,
      category_id: row.categoryId,
    }),
  });
  if (!res.ok) throw new Error("Falha ao salvar regra do favorecido.");
}

export function CategorizeView({
  movements,
  categories,
}: {
  movements: Movement[];
  categories: Category[];
}) {
  const router = useRouter();
  const [rows, setRows] = useState<Row[]>(() =>
    movements.map((movement) => ({
      movement,
      categoryId: "",
      suggested: false,
      remember: false,
    })),
  );
  const [selected, setSelected] = useState<Set<string>>(() => new Set());
  const [bulkCategoryId, setBulkCategoryId] = useState("");
  const [suggesting, setSuggesting] = useState(movements.length > 0);
  const [suggestError, setSuggestError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [saveProgress, setSaveProgress] = useState({ done: 0, total: 0 });
  const [saveError, setSaveError] = useState<string | null>(null);
  const [savedCount, setSavedCount] = useState(0);
  const suggestionRequested = useRef(false);

  function applySuggestionResponse(data: SuggestionResponse) {
    const byKey = new Map((data.suggestions ?? []).map((s) => [s.fitid, s.category_id]));
    setRows((prev) =>
      prev.map((row) => {
        const categoryId = byKey.get(rowKey(row.movement));
        return categoryId ? { ...row, categoryId, suggested: true } : row;
      }),
    );
    if (typeof data.error === "string") setSuggestError(data.error);
  }

  useEffect(() => {
    if (movements.length === 0) return;
    if (suggestionRequested.current) return;
    suggestionRequested.current = true;
    let alive = true;
    requestSuggestions(movements)
      .then((data) => {
        if (!alive) return;
        const byKey = new Map((data.suggestions ?? []).map((s) => [s.fitid, s.category_id]));
        setRows((prev) =>
          prev.map((row) => {
            const categoryId = byKey.get(rowKey(row.movement));
            return categoryId ? { ...row, categoryId, suggested: true } : row;
          }),
        );
        if (typeof data.error === "string") setSuggestError(data.error);
      })
      .catch((err) => {
        if (alive) {
          setSuggestError(
            err instanceof Error
              ? err.message
              : "Não foi possível sugerir categorias com IA agora. Escolha manualmente.",
          );
        }
      })
      .finally(() => {
        if (alive) setSuggesting(false);
      });
    return () => {
      alive = false;
    };
  }, [movements]);

  async function retrySuggestions() {
    setSuggesting(true);
    setSuggestError(null);
    try {
      const data = await requestSuggestions(movements);
      applySuggestionResponse(data);
    } catch (err) {
      setSuggestError(
        err instanceof Error
          ? err.message
          : "Não foi possível sugerir categorias com IA agora. Escolha manualmente.",
      );
    } finally {
      setSuggesting(false);
    }
  }

  function updateRow(key: string, patch: Partial<Row>) {
    setRows((prev) =>
      prev.map((row) => (rowKey(row.movement) === key ? { ...row, ...patch } : row)),
    );
  }

  function toggleSelected(key: string) {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });
  }

  function toggleAll() {
    setSelected((prev) =>
      prev.size === rows.length ? new Set() : new Set(rows.map((r) => rowKey(r.movement))),
    );
  }

  function applyBulkCategory() {
    if (!bulkCategoryId) return;
    setRows((prev) =>
      prev.map((row) =>
        selected.has(rowKey(row.movement))
          ? { ...row, categoryId: bulkCategoryId, suggested: false }
          : row,
      ),
    );
    setSelected(new Set());
  }

  async function save() {
    const toSave = rows.filter((r) => r.categoryId);
    if (toSave.length === 0) {
      setSaveError("Escolha ao menos uma categoria para salvar.");
      return;
    }
    setSaving(true);
    setSaveError(null);
    setSaveProgress({ done: 0, total: toSave.length });
    const failed: Row[] = [];
    const savedKeys = new Set<string>();
    let saved = 0;
    for (let i = 0; i < toSave.length; i++) {
      const row = toSave[i];
      try {
        await patchCategory(row);
        if (row.remember) await saveRememberRule(row);
        saved++;
        savedKeys.add(rowKey(row.movement));
      } catch {
        failed.push(row);
      }
      setSaveProgress({ done: i + 1, total: toSave.length });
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
    }
    setRows((prev) =>
      prev.filter((row) => !savedKeys.has(rowKey(row.movement))),
    );
    setSelected((prev) => {
      const next = new Set(prev);
      for (const key of savedKeys) next.delete(key);
      return next;
    });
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
            className="inline-flex h-11 items-center justify-center rounded-md bg-primary px-5 text-sm font-semibold text-primary-foreground"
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

  const readyCount = rows.filter((r) => r.categoryId).length;
  const selectedCount = rows.filter((r) => r.categoryId).length;
  const allSelected = selected.size === rows.length;
  const progressPct = rows.length > 0 ? Math.round((readyCount / rows.length) * 100) : 0;
  const bulkCategories = bulkCategoryId
    ? categories.filter((c) =>
        rows.some(
          (r) => selected.has(rowKey(r.movement)) && r.movement.kind === c.kind,
        ),
      )
    : categories;

  return (
    <div className="space-y-4">
      <div className="space-y-3 rounded-lg border bg-card p-4 shadow-card dark:shadow-none">
        <div className="flex min-w-0 flex-wrap items-center justify-between gap-3">
          <div className="min-w-0">
            <p className="text-sm font-semibold">
              {saving
                ? `Salvando ${saveProgress.done} de ${saveProgress.total}...`
                : `${readyCount} de ${rows.length} prontos para salvar`}
            </p>
            <p className="text-xs text-muted-foreground">
              Revise as sugestões da IA, selecione em lote se quiser e confirme.
            </p>
          </div>
          <Button
            variant="default"
            onClick={save}
            disabled={saving || selectedCount === 0}
          >
            {saving
              ? `Salvando ${saveProgress.done} de ${saveProgress.total}...`
              : `Salvar ${selectedCount} ${selectedCount === 1 ? "categoria" : "categorias"}`}
          </Button>
        </div>
        <div
          className="h-2 w-full overflow-hidden rounded-full bg-muted"
          role="progressbar"
          aria-label="Progresso da categorização"
          aria-valuemin={0}
          aria-valuemax={rows.length}
          aria-valuenow={readyCount}
        >
          <div
            className="h-full rounded-full bg-brand transition-[width]"
            style={{ width: `${saving ? Math.round((saveProgress.done / Math.max(1, saveProgress.total)) * 100) : progressPct}%` }}
          />
        </div>
      </div>

      <div className="flex min-w-0 flex-wrap items-center gap-2 rounded-lg border bg-card p-3 shadow-card dark:shadow-none">
        <label className="inline-flex min-h-11 items-center gap-2 pr-2 text-xs font-medium">
          <input
            type="checkbox"
            checked={allSelected}
            onChange={toggleAll}
            aria-label="Selecionar todos"
            className="size-4 accent-[var(--brand)]"
          />
          Selecionar todos
        </label>
        <select
          aria-label="Categoria para os selecionados"
          value={bulkCategoryId}
          onChange={(e) => setBulkCategoryId(e.target.value)}
          className="h-11 min-w-0 flex-1 rounded-md border border-input bg-muted px-3 text-base outline-none focus-visible:ring-2 focus-visible:ring-ring md:text-sm dark:bg-card"
        >
          <option value="">Categoria para os selecionados</option>
          {bulkCategories.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name} ({c.kind === "income" ? "receita" : "despesa"})
            </option>
          ))}
        </select>
        <Button
          variant="outline"
          onClick={applyBulkCategory}
          disabled={selected.size === 0 || !bulkCategoryId}
        >
          Aplicar aos selecionados
        </Button>
      </div>

      {suggesting && (
        <p className="flex items-center gap-2 text-xs font-medium text-brand-text">
          <Sparkles className="size-4 animate-pulse" aria-hidden="true" />
          Sugerindo categorias com IA...
        </p>
      )}
      {suggestError && (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 rounded-md bg-amber-soft px-3 py-2 text-xs text-amber-foreground"
        >
          <span>{suggestError}</span>
          <Button
            variant="outline"
            className="h-11 px-3 text-xs"
            onClick={retrySuggestions}
            disabled={suggesting}
          >
            {suggesting ? "Tentando..." : "Tentar novamente"}
          </Button>
        </div>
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
          const key = rowKey(m);
          const kindCategories = categories.filter((c) => c.kind === m.kind);
          const selectId = `cat-${key.replace(/[^a-zA-Z0-9_-]/g, "-")}`;
          const isSelected = selected.has(key);
          return (
            <li
              key={key}
              className="min-w-0 space-y-3 rounded-lg border bg-card p-4 shadow-card dark:shadow-none"
            >
              <div className="flex min-w-0 items-start gap-3">
                <input
                  type="checkbox"
                  checked={isSelected}
                  onChange={() => toggleSelected(key)}
                  aria-label={`Selecionar ${parsed.title}`}
                  className="mt-1 size-5 shrink-0 accent-[var(--brand)]"
                />
                <div className="min-w-0 flex-1">
                  <div className="flex min-w-0 items-start justify-between gap-3">
                    <div className="min-w-0">
                      <p className="break-words text-sm font-semibold">{parsed.title}</p>
                      <p className="break-words text-xs text-muted-foreground">
                        {[parsed.subtitle, formatDateBR(m.occurred_on)]
                          .filter(Boolean)
                          .join(" · ")}
                      </p>
                      <p className="mt-1 break-words text-xs text-muted-foreground">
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

                  <div className="mt-3 space-y-1.5">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <label htmlFor={selectId} className="text-xs font-medium">
                        Nova categoria
                      </label>
                      {row.suggested && (
                        <span
                          aria-label="Sugestão da IA"
                          className="inline-flex items-center gap-1 rounded-full bg-brand-soft px-2 py-0.5 text-xs font-semibold text-brand-text"
                        >
                          <Sparkles className="size-3" aria-hidden="true" /> Sugestão da IA
                        </span>
                      )}
                    </div>
                    <select
                      id={selectId}
                      value={row.categoryId}
                      onChange={(e) =>
                        updateRow(key, { categoryId: e.target.value, suggested: false })
                      }
                      className="h-11 w-full rounded-md border border-input bg-muted px-3 text-base outline-none focus-visible:ring-2 focus-visible:ring-ring md:text-sm dark:bg-card"
                    >
                      <option value="">Selecione uma categoria</option>
                      {kindCategories.map((c) => (
                        <option key={c.id} value={c.id}>
                          {c.name}
                        </option>
                      ))}
                    </select>
                    <label className="inline-flex min-h-11 cursor-pointer items-center gap-2 text-xs text-muted-foreground">
                      <input
                        type="checkbox"
                        checked={row.remember}
                        onChange={(e) => updateRow(key, { remember: e.target.checked })}
                        aria-label={`Lembrar categoria para ${parsed.title}`}
                        className="size-4 accent-[var(--brand)]"
                      />
                      Lembrar para este favorecido
                    </label>
                  </div>
                </div>
              </div>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
