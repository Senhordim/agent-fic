"use client";

import { useState } from "react";
import { Pencil, Plus, Tags } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { Category } from "@/lib/types";
import { CategoryFormSheet } from "@/components/categories/category-form-sheet";

import { PageHeader } from "@/components/shell/page-header";
import { EmptyState } from "@/components/ui/empty-state";
export function CategoriesView({ categories }: { categories: Category[] }) {
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Category | null>(null);

  function openNew() {
    setEditing(null);
    setOpen(true);
  }
  function openEdit(c: Category) {
    setEditing(c);
    setOpen(true);
  }

  const groups: { kind: string; label: string; items: Category[] }[] = [
    { kind: "expense", label: "Despesas", items: categories.filter((c) => c.kind === "expense") },
    { kind: "income", label: "Receitas", items: categories.filter((c) => c.kind === "income") },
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
                <li key={c.id} className="flex items-center gap-3 px-4 py-2.5">
                  <span
                    className="size-3.5 shrink-0 rounded-full"
                    style={{ backgroundColor: c.color }}
                    aria-hidden="true"
                  />
                  <span className="min-w-0 flex-1 truncate text-sm">{c.name}</span>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="size-11 shrink-0"
                    aria-label={`Editar ${c.name}`}
                    onClick={() => openEdit(c)}
                  >
                    <Pencil className="size-4" aria-hidden="true" />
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
