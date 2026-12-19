"use client";

import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { ApiError, browserApi } from "@/lib/api";
import { cn } from "@/lib/utils";
import type { Category } from "@/lib/types";
import {
  Field,
  FormFooter,
  NativeSelect,
} from "@/components/quick-add/quick-add-forms";

const PALETTE = [
  "#ef4444",
  "#f97316",
  "#eab308",
  "#16a34a",
  "#06b6d4",
  "#3b82f6",
  "#8b5cf6",
  "#ec4899",
];

export function CategoryFormSheet({
  open,
  onOpenChange,
  category,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  category: Category | null;
}) {
  const router = useRouter();
  const [name, setName] = useState(category?.name ?? "");
  const [kind, setKind] = useState<string>(category?.kind ?? "expense");
  const [color, setColor] = useState(category?.color ?? PALETTE[0]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const isEdit = category !== null;

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!name.trim()) {
      setError("Informe o nome da categoria.");
      return;
    }
    setLoading(true);
    setError(null);
    try {
      if (isEdit) {
        await browserApi(`/v1/categories/${category.id}`, {
          method: "PATCH",
          body: JSON.stringify({ name: name.trim(), color }),
        });
      } else {
        await browserApi("/v1/categories", {
          method: "POST",
          body: JSON.stringify({ name: name.trim(), kind, color }),
        });
      }
      onOpenChange(false);
      router.refresh();
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Não foi possível conectar. Tente novamente.",
      );
      setLoading(false);
    }
  }

  async function runAction(action: "archive" | "delete") {
    if (!category) return;
    setLoading(true);
    setError(null);
    try {
      if (action === "archive") {
        await browserApi(`/v1/categories/${category.id}`, {
          method: "PATCH",
          body: JSON.stringify({ archived: true }),
        });
      } else {
        await browserApi(`/v1/categories/${category.id}`, { method: "DELETE" });
      }
      onOpenChange(false);
      router.refresh();
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Não foi possível conectar. Tente novamente.",
      );
      setLoading(false);
    }
  }

  return (
    <Sheet
      open={open}
      onOpenChange={(next) => {
        if (!next) setError(null);
        onOpenChange(next);
      }}
    >
      <SheetContent
        side="bottom"
        className="mx-auto max-h-[92dvh] w-full max-w-md gap-3 overflow-y-auto rounded-t-2xl px-4 pb-6"
      >
        <SheetHeader className="gap-1 text-left">
          <SheetTitle className="text-base">
            {isEdit ? "Editar categoria" : "Nova categoria"}
          </SheetTitle>
          <SheetDescription className="sr-only">Dados da categoria</SheetDescription>
        </SheetHeader>
        <form onSubmit={onSubmit} className="space-y-3">
          <Field label="Nome" htmlFor="cat-name">
            <Input id="cat-name" maxLength={40} className="h-11" value={name} onChange={(e) => setName(e.target.value)} />
          </Field>
          <Field label="Tipo" htmlFor="cat-kind">
            <NativeSelect id="cat-kind" value={kind} onChange={setKind}>
              <option value="expense">Despesa</option>
              <option value="income">Receita</option>
            </NativeSelect>
          </Field>
          {isEdit && (
            <p className="text-xs text-muted-foreground">
              O tipo de uma categoria não pode ser alterado depois de criada.
            </p>
          )}
          <div className="space-y-1.5">
            <p className="text-sm font-medium">Cor</p>
            <div className="flex flex-wrap gap-2">
              {PALETTE.map((c) => (
                <button
                  key={c}
                  type="button"
                  aria-label={`Cor ${c}`}
                  aria-pressed={color === c}
                  onClick={() => setColor(c)}
                  className={cn(
                    "size-11 rounded-full ring-offset-2 ring-offset-background",
                    color === c ? "ring-2 ring-ring" : "",
                  )}
                  style={{ backgroundColor: c }}
                />
              ))}
            </div>
          </div>
          <FormFooter
            error={error}
            loading={loading}
            label="Salvar categoria"
            loadingLabel="Salvando..."
          />
          {isEdit && (
            <div className="grid grid-cols-2 gap-2">
              <Button
                type="button"
                variant="outline"
                className="h-11"
                onClick={() => runAction("archive")}
                disabled={loading}
              >
                Arquivar categoria
              </Button>
              <Button
                type="button"
                variant="destructive"
                className="h-11"
                onClick={() => runAction("delete")}
                disabled={loading}
              >
                Excluir categoria
              </Button>
            </div>
          )}
        </form>
      </SheetContent>
    </Sheet>
  );
}
