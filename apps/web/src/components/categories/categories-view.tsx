"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Archive, Pencil, Plus, Search, Tags } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { ApiError, browserApi } from "@/lib/api";
import { CategoryIcon } from "@/components/movements/category-icon";
import { Money } from "@/components/ui/money";
import type { Category } from "@/lib/types";
import { CategoryFormSheet } from "@/components/categories/category-form-sheet";

import { PageHeader } from "@/components/shell/page-header";
import { EmptyState } from "@/components/ui/empty-state";
export function CategoriesView({
  categories,
  totals = {},
}: {
  categories: Category[];
  totals?: Record<string, number>;
}) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Category | null>(null);
  const [search, setSearch] = useState("");
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function archive(c: Category) {
    setBusyId(c.id);
    setError(null);
    try {
      await browserApi(`/v1/categories/${c.id}`, {
        method: "PATCH",
        body: JSON.stringify({ archived: true }),
      });
      router.refresh();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Não foi possível arquivar a categoria.");
    } finally {
      setBusyId(null);
    }
  }

  const term = search.trim().toLowerCase();
  const filtered = term
    ? categories.filter((c) => c.name.toLowerCase().includes(term))
    : categories;

  function openNew() {
    setEditing(null);
    setOpen(true);
  }
  function openEdit(c: Category) {
    setEditing(c);
    setOpen(true);
  }

  const groups: { kind: string; label: string; items: Category[] }[] = [
    { kind: "expense", label: "Despesas", items: filtered.filter((c) => c.kind === "expense") },
    { kind: "income", label: "Receitas", items: filtered.filter((c) => c.kind === "income") },
  ];

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <PageHeader
        eyebrow="Organização"
        title="Categorias"
        description="Classifique receitas e despesas para acompanhar melhor seus gastos."
        actions={
          <Button className="h-11" onClick={openNew}>
            <Plus className="size-4" aria-hidden="true" /> Nova categoria
          </Button>
        }
      />

      <div className="relative max-w-md">
        <Search
          className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
          aria-hidden="true"
        />
        <Input
          aria-label="Buscar categoria"
          placeholder="Buscar categoria..."
          className="h-11 pl-9"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
      </div>

      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}

      {groups.map((g) => (
        <section key={g.kind} className="space-y-2">
          <h2 className="text-sm font-semibold">{g.label}</h2>
          {g.items.length === 0 ? (
            <EmptyState
              icon={Tags}
              title={`Nenhuma categoria de ${g.label.toLowerCase()}`}
              description="Crie uma categoria para classificar seus lançamentos."
              className="p-5"
            />
          ) : (
            <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
              {g.items.map((c) => (
                <li key={c.id} className="flex min-w-0 items-center gap-3 px-4 py-2.5">
                  <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-brand-soft text-brand-text">
                    <CategoryIcon icon={c.icon} className="size-5" />
                  </span>
                  <span className="min-w-0 flex-1">
                    <span className="flex items-center gap-2">
                      <span className="truncate text-sm font-medium">{c.name}</span>
                      <span
                        className="size-2 shrink-0 rounded-full"
                        style={{ backgroundColor: c.color }}
                        aria-hidden="true"
                      />
                    </span>
                    {c.kind === "expense" && (
                      <span className="mt-0.5 flex items-center gap-1 text-xs text-muted-foreground">
                        Gasto no mês:{" "}
                        <Money
                          value={totals[c.id] ?? 0}
                          tone="auto"
                          className="text-xs font-semibold"
                        />
                      </span>
                    )}
                  </span>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="size-11 shrink-0"
                    aria-label={`Editar ${c.name}`}
                    onClick={() => openEdit(c)}
                  >
                    <Pencil className="size-4" aria-hidden="true" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="size-11 shrink-0"
                    aria-label={`Arquivar ${c.name}`}
                    title="Arquivar categoria"
                    disabled={busyId === c.id}
                    onClick={() => archive(c)}
                  >
                    <Archive className="size-4" aria-hidden="true" />
                  </Button>
                </li>
              ))}
            </ul>
          )}
        </section>
      ))}

      {open && (
        <CategoryFormSheet
          key={editing?.id ?? "new"}
          open={open}
          onOpenChange={setOpen}
          category={editing}
        />
      )}
    </div>
  );
}
