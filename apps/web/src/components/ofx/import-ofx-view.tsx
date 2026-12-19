"use client";

import { useRef, useState, type FormEvent } from "react";
import Link from "next/link";
import { CheckCircle2, FileUp, RotateCcw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { ApiError, browserApi } from "@/lib/api";
import { formatBRL, formatDateBR, formatDateTimeBR } from "@/lib/format";
import type {
  BankAccount,
  Category,
  OFXEntryPreview,
  OFXImportRequest,
  OFXImportResponse,
  OFXPreviewResponse,
  OFXUnmatchedExisting,
} from "@/lib/types";

type NewRow = {
  entry: OFXEntryPreview;
  selected: boolean;
  description: string;
  categoryId: string;
};

type Decision = "keep" | "delete" | "ignore";

function kindLabel(kind: string): string {
  return kind === "income" ? "Entrada" : "Saída";
}

function signedAmount(kind: string, cents: number): string {
  return `${kind === "income" ? "+ " : "- "}${formatBRL(cents)}`;
}

function sourceLabel(source: string): string {
  if (source === "ai") return "Sugerida pela IA";
  if (source === "history") return "Sugerida pelo histórico";
  if (source === "rule") return "Sugerida pela regra do favorecido";
  return "Categoria padrão";
}

function existingBadge(status: string): string {
  return status === "matched_existing"
    ? "Conciliado com lançamento existente"
    : "Já importado";
}

function ResultCard({
  result,
  onReset,
}: {
  result: OFXImportResponse;
  onReset: () => void;
}) {
  return (
    <Card data-testid="ofx-result">
      <CardHeader className="space-y-1">
        <CardTitle className="flex items-center gap-2">
          <CheckCircle2 className="size-5 text-brand" aria-hidden="true" />
          Importação concluída
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-4">
        <dl className="grid grid-cols-2 gap-3 text-sm">
          <div>
            <dt className="text-xs text-muted-foreground">Importados</dt>
            <dd className="text-lg font-semibold tabular-nums" data-testid="ofx-result-imported">
              {result.imported}
            </dd>
          </div>
          <div>
            <dt className="text-xs text-muted-foreground">Já existentes</dt>
            <dd className="text-lg font-semibold tabular-nums" data-testid="ofx-result-existing">
              {result.already_existing}
            </dd>
          </div>
          <div>
            <dt className="text-xs text-muted-foreground">Conciliados</dt>
            <dd className="font-medium tabular-nums">{result.matched}</dd>
          </div>
          <div>
            <dt className="text-xs text-muted-foreground">Excluídos</dt>
            <dd className="font-medium tabular-nums">{result.deleted}</dd>
          </div>
          <div>
            <dt className="text-xs text-muted-foreground">Ignorados</dt>
            <dd className="font-medium tabular-nums">{result.ignored}</dd>
          </div>
          <div>
            <dt className="text-xs text-muted-foreground">Mantidos</dt>
            <dd className="font-medium tabular-nums">{result.kept}</dd>
          </div>
        </dl>
        <div className="flex flex-col gap-2">
          <Link
            href="/movimentos"
            className="inline-flex h-11 items-center justify-center rounded-lg bg-primary px-4 text-sm font-medium text-primary-foreground"
          >
            Ver movimentos
          </Link>
          <Button variant="outline" className="h-11" onClick={onReset}>
            <RotateCcw className="size-4" aria-hidden="true" />
            Importar outro extrato
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}

const MAX_OFX_BYTES = 2 * 1024 * 1024;

function validateOfxFile(file: File): string | null {
  if (!/\.ofx$/i.test(file.name)) return "Envie um arquivo com extensão .ofx.";
  if (file.size === 0) return "O arquivo de extrato está vazio.";
  if (file.size > MAX_OFX_BYTES) return "Arquivo OFX muito grande (máximo 2 MiB).";
  return null;
}

function ImportStepper({ step }: { step: 0 | 1 | 2 }) {
  const steps = ["Enviar", "Revisar", "Confirmar"];
  return (
    <ol className="grid grid-cols-3 gap-2" aria-label="Etapas da importação">
      {steps.map((label, index) => (
        <li
          key={label}
          aria-current={index === step ? "step" : undefined}
          className="flex min-w-0 items-center gap-2 rounded-md border border-border bg-card px-2.5 py-2 text-xs"
        >
          <span
            className={
              index <= step
                ? "flex size-6 shrink-0 items-center justify-center rounded-full bg-brand-soft text-brand-text font-bold"
                : "flex size-6 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground font-bold"
            }
          >
            {index + 1}
          </span>
          <span className={index === step ? "truncate font-semibold text-foreground" : "truncate text-muted-foreground"}>
            {label}
          </span>
        </li>
      ))}
    </ol>
  );
}

export function ImportOfxView({
  accounts,
  categories,
  lastImportedAt = null,
}: {
  accounts: BankAccount[];
  categories: Category[];
  lastImportedAt?: string | null;
}) {
  const activeAccounts = accounts.filter((a) => !a.archived_at);
  const activeCategories = categories.filter((c) => !c.archived_at);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [accountId, setAccountId] = useState(activeAccounts[0]?.id ?? "");
  const [file, setFile] = useState<File | null>(null);
  const [fileInputKey, setFileInputKey] = useState(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [dragging, setDragging] = useState(false);

  const [preview, setPreview] = useState<OFXPreviewResponse | null>(null);
  const [newRows, setNewRows] = useState<NewRow[]>([]);
  const [decisions, setDecisions] = useState<Record<string, Decision>>({});
  const [confirming, setConfirming] = useState(false);
  const [result, setResult] = useState<OFXImportResponse | null>(null);

  function resetAll() {
    setPreview(null);
    setNewRows([]);
    setDecisions({});
    setResult(null);
    setFile(null);
    setError(null);
    setFileInputKey((k) => k + 1);
    if (fileInputRef.current) {
      fileInputRef.current.value = "";
    }
  }

  async function readErrorMessage(res: Response): Promise<string> {
    try {
      const data = (await res.json()) as { error?: { message?: unknown } };
      if (typeof data?.error?.message === "string" && data.error.message.trim()) {
        return data.error.message;
      }
    } catch {
      // resposta sem JSON
    }
    return "Não foi possível analisar o extrato. Tente novamente.";
  }

  function selectFile(next: File | null) {
    if (!next) {
      setFile(null);
      return;
    }
    const validation = validateOfxFile(next);
    if (validation) {
      setError(validation);
      setFile(null);
      return;
    }
    setError(null);
    setFile(next);
  }

  async function analyze(e: FormEvent) {
    e.preventDefault();
    setResult(null);
    if (!accountId) {
      setError("Selecione uma conta bancária.");
      return;
    }
    if (!file) {
      setError((prev) => prev ?? "Selecione um arquivo de extrato (OFX).");
      return;
    }
    setLoading(true);
    try {
      const form = new FormData();
      form.set("bank_account_id", accountId);
      form.set("file", file);
      const res = await fetch("/api/import/ofx/preview", { method: "POST", body: form });
      if (!res.ok) {
        setError(await readErrorMessage(res));
        return;
      }
      const data = (await res.json()) as OFXPreviewResponse;
      setPreview(data);
      setNewRows(
        data.entries
          .filter((entry) => entry.status === "new")
          .map((entry) => ({
            entry,
            selected: true,
            description: entry.description,
            categoryId: entry.suggested_category_id ?? "",
          })),
      );
      const initialDecisions: Record<string, Decision> = {};
      for (const u of data.unmatched_existing) {
        initialDecisions[u.id] = "keep";
      }
      setDecisions(initialDecisions);
    } catch {
      setError("Não foi possível analisar o extrato. Tente novamente.");
    } finally {
      setLoading(false);
    }
  }

  function updateRow(fitid: string, patch: Partial<NewRow>) {
    setNewRows((rows) =>
      rows.map((r) => (r.entry.fitid === fitid ? { ...r, ...patch } : r)),
    );
  }

  function setAllSelected(selected: boolean) {
    setNewRows((rows) => rows.map((r) => ({ ...r, selected })));
  }

  function setDecision(id: string, action: Decision) {
    setDecisions((prev) => ({ ...prev, [id]: action }));
  }

  async function confirmImport() {
    if (!preview) return;
    setError(null);
    const selected = newRows.filter((r) => r.selected);
    if (selected.some((r) => !r.categoryId)) {
      setError("Selecione uma categoria para todos os lançamentos marcados.");
      return;
    }
    if (selected.some((r) => r.description.trim() === "")) {
      setError("A descrição não pode ficar vazia.");
      return;
    }
    const body: OFXImportRequest = {
      bank_account_id: accountId,
      file_name: preview.file.name,
      period_start: preview.file.period_start,
      period_end: preview.file.period_end,
      entries: selected.map((r) => ({
        fitid: r.entry.fitid,
        occurred_on: r.entry.occurred_on,
        kind: r.entry.kind,
        amount_cents: r.entry.amount_cents,
        description: r.description.trim(),
        category_id: r.categoryId,
      })),
      matched_existing: preview.entries
        .filter((e) => e.status === "matched_existing" && e.matched_transaction_id)
        .map((e) => ({ fitid: e.fitid, transaction_id: e.matched_transaction_id as string })),
      existing_decisions: preview.unmatched_existing.map((u) => ({
        transaction_id: u.id,
        action: decisions[u.id] ?? "keep",
      })),
    };
    setConfirming(true);
    try {
      const res = await browserApi<OFXImportResponse>("/v1/ofx/import", {
        method: "POST",
        body: JSON.stringify(body),
      });
      setResult(res);
      setPreview(null);
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "Não foi possível gravar a importação. Tente novamente.",
      );
    } finally {
      setConfirming(false);
    }
  }

  if (activeAccounts.length === 0) {
    return (
      <Card>
        <CardContent className="space-y-2 p-4 text-sm">
          <p>Nenhuma conta bancária ativa.</p>
          <p className="text-muted-foreground">
            Cadastre uma conta antes de importar um extrato.{" "}
            <Link href="/mais/contas" className="font-medium text-foreground underline underline-offset-2">
              Cadastre uma conta
            </Link>
            .
          </p>
        </CardContent>
      </Card>
    );
  }

  if (result) {
    return (
      <div className="space-y-4">
        <ImportStepper step={2} />
        <ResultCard result={result} onReset={resetAll} />
      </div>
    );
  }

  const existingEntries = preview
    ? preview.entries.filter((e) => e.status !== "new")
    : [];
  const unmatched: OFXUnmatchedExisting[] = preview?.unmatched_existing ?? [];
  const selectedCount = newRows.filter((r) => r.selected).length;

  return (
    <div className="space-y-4">
      <ImportStepper step={result ? 2 : preview ? 1 : 0} />
      {!preview && (
        <Card>
          <CardHeader className="space-y-1">
            <CardTitle className="flex items-center gap-2">
              <FileUp className="size-4 text-muted-foreground" aria-hidden="true" />
              Enviar extrato
            </CardTitle>
          </CardHeader>
          <CardContent>
            {lastImportedAt && (
              <p className="mb-3 text-xs text-muted-foreground" data-testid="ofx-last-import">
                Último extrato importado em {formatDateTimeBR(lastImportedAt)}
              </p>
            )}
            <form onSubmit={analyze} className="space-y-3">
              <div className="space-y-1.5">
                <Label htmlFor="ofx-account">Conta bancária</Label>
                <select
                  id="ofx-account"
                  value={accountId}
                  onChange={(e) => setAccountId(e.target.value)}
                  className="h-11 w-full rounded-lg border border-input bg-background px-2.5 text-base outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
                >
                  {activeAccounts.map((a) => (
                    <option key={a.id} value={a.id}>
                      {a.name}
                    </option>
                  ))}
                </select>
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="ofx-file">Arquivo de extrato (OFX)</Label>
                <div
                  onDragOver={(e) => {
                    e.preventDefault();
                    setDragging(true);
                  }}
                  onDragLeave={() => setDragging(false)}
                  onDrop={(e) => {
                    e.preventDefault();
                    setDragging(false);
                    selectFile(e.dataTransfer.files?.[0] ?? null);
                  }}
                  className={
                    dragging
                      ? "rounded-lg border-2 border-dashed border-brand bg-brand-soft p-4"
                      : "rounded-lg border-2 border-dashed border-border bg-background p-4"
                  }
                >
                  <p className="text-sm font-medium text-foreground">
                    Arraste o arquivo .ofx aqui ou selecione abaixo
                  </p>
                  <p className="mt-1 text-xs text-muted-foreground">
                    Máximo 2 MiB. Nada é gravado antes de você revisar e confirmar.
                  </p>
                  <input
                    key={fileInputKey}
                    ref={fileInputRef}
                    id="ofx-file"
                    type="file"
                    accept=".ofx,application/x-ofx,text/plain"
                    onChange={(e) => selectFile(e.target.files?.[0] ?? null)}
                    className="mt-3 block w-full rounded-lg border border-input bg-background px-2.5 py-2 text-sm file:mr-3 file:rounded-md file:border-0 file:bg-muted file:px-2 file:py-1 file:text-xs file:font-medium"
                  />
                  {file && (
                    <p className="mt-2 text-xs font-medium text-brand-text" data-testid="ofx-selected-file">
                      {file.name} ({(file.size / 1024).toFixed(1)} KiB)
                    </p>
                  )}
                </div>
              </div>
              <p role="alert" data-testid="ofx-error" className="min-h-5 text-sm text-destructive">
                {error}
              </p>
              <Button type="submit" className="h-11 w-full" disabled={loading}>
                {loading ? "Lendo extrato..." : "Analisar extrato"}
              </Button>
            </form>
          </CardContent>
        </Card>
      )}

      {preview && (
        <div data-testid="ofx-preview" className="space-y-4">
          <Card>
            <CardContent className="space-y-2 p-4 text-sm">
              <p className="font-medium">{preview.file.name}</p>
              <p className="text-xs text-muted-foreground">
                {formatDateBR(preview.file.period_start)} a{" "}
                {formatDateBR(preview.file.period_end)}
                {preview.file.bank_id ? ` · banco ${preview.file.bank_id}` : ""}
                {preview.file.account_id ? ` · conta ${preview.file.account_id}` : ""}
              </p>
              <div className="flex flex-wrap gap-2 text-xs">
                <span className="rounded-full bg-muted px-2 py-0.5" data-testid="ofx-summary-new">
                  {preview.summary.new} novos
                </span>
                <span className="rounded-full bg-muted px-2 py-0.5">
                  {preview.summary.matched_existing} conciliados
                </span>
                <span className="rounded-full bg-muted px-2 py-0.5">
                  {preview.summary.already_imported} já importados
                </span>
                <span className="rounded-full bg-muted px-2 py-0.5">
                  {preview.summary.unmatched_existing} fora do extrato
                </span>
              </div>
            </CardContent>
          </Card>

          <section data-testid="ofx-new-section" className="space-y-2">
            <div className="flex items-center justify-between gap-2">
              <h2 className="text-sm font-semibold">Novos lançamentos ({newRows.length})</h2>
              <div className="flex gap-2">
                <button
                  type="button"
                  className="text-xs font-medium text-brand-text underline underline-offset-2"
                  onClick={() => setAllSelected(true)}
                >
                  Selecionar todos
                </button>
                <button
                  type="button"
                  className="text-xs font-medium text-muted-foreground underline underline-offset-2"
                  onClick={() => setAllSelected(false)}
                >
                  Desmarcar todos
                </button>
              </div>
            </div>
            {newRows.length === 0 ? (
              <p className="rounded-lg border border-dashed bg-card p-5 text-sm text-muted-foreground">
                Nenhum lançamento novo neste extrato.
              </p>
            ) : (
              <ul className="space-y-2">
                {newRows.map((row) => (
                  <li
                    key={row.entry.fitid}
                    data-testid="ofx-new-row"
                    data-fitid={row.entry.fitid}
                    className="space-y-2 rounded-lg border bg-card shadow-card dark:shadow-none p-3"
                  >
                    <div className="flex items-start gap-3">
                      <input
                        type="checkbox"
                        checked={row.selected}
                        onChange={(e) => updateRow(row.entry.fitid, { selected: e.target.checked })}
                        aria-label={`Incluir ${row.entry.description}`}
                        className="mt-1 size-4 shrink-0 accent-brand"
                      />
                      <div className="min-w-0 flex-1">
                        <p className="text-xs text-muted-foreground">
                          {formatDateBR(row.entry.occurred_on)} · {kindLabel(row.entry.kind)}
                        </p>
                        <p className="text-sm font-semibold tabular-nums">
                          {signedAmount(row.entry.kind, row.entry.amount_cents)}
                        </p>
                        <p className="text-xs text-muted-foreground">
                          {sourceLabel(row.entry.suggestion_source)}
                        </p>
                      </div>
                    </div>
                    <div className="grid gap-2">
                      <input
                        type="text"
                        maxLength={120}
                        value={row.description}
                        onChange={(e) => updateRow(row.entry.fitid, { description: e.target.value })}
                        aria-label={`Descrição de ${row.entry.description}`}
                        className="h-11 w-full rounded-lg border border-input bg-background px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
                      />
                      <select
                        value={row.categoryId}
                        onChange={(e) => updateRow(row.entry.fitid, { categoryId: e.target.value })}
                        aria-label={`Categoria de ${row.entry.description}`}
                        className="h-11 w-full rounded-lg border border-input bg-background px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
                      >
                        <option value="">Selecione uma categoria</option>
                        {activeCategories
                          .filter((c) => c.kind === row.entry.kind)
                          .map((c) => (
                            <option key={c.id} value={c.id}>
                              {c.name}
                            </option>
                          ))}
                      </select>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </section>

          {existingEntries.length > 0 && (
            <section data-testid="ofx-existing-entries" className="space-y-2">
              <h2 className="text-sm font-semibold">Já no app ({existingEntries.length})</h2>
              <ul className="divide-y overflow-hidden rounded-lg border bg-card shadow-card dark:shadow-none">
                {existingEntries.map((entry) => (
                  <li key={entry.fitid} className="flex items-start justify-between gap-3 px-3 py-2.5">
                    <div className="min-w-0">
                      <p className="truncate text-sm">{entry.description}</p>
                      <p className="text-xs text-muted-foreground">
                        {formatDateBR(entry.occurred_on)} · {kindLabel(entry.kind)}
                      </p>
                    </div>
                    <div className="shrink-0 text-right">
                      <p className="text-sm font-medium tabular-nums">
                        {signedAmount(entry.kind, entry.amount_cents)}
                      </p>
                      <p className="text-xs text-muted-foreground">{existingBadge(entry.status)}</p>
                    </div>
                  </li>
                ))}
              </ul>
            </section>
          )}

          {unmatched.length > 0 && (
            <section data-testid="ofx-unmatched-section" className="space-y-2">
              <h2 className="text-sm font-semibold">
                Fora do extrato ({unmatched.length})
              </h2>
              <p className="text-xs text-muted-foreground">
                Estes lançamentos estão no app no período, mas não apareceram no arquivo.
                Escolha o que fazer com cada um: manter, excluir ou ignorar (mantém e não
                mostra de novo nas próximas importações).
              </p>
              <ul className="space-y-2">
                {unmatched.map((u) => {
                  const action = decisions[u.id] ?? "keep";
                  return (
                    <li
                      key={u.id}
                      data-testid="ofx-unmatched-row"
                      className="space-y-2 rounded-lg border bg-card shadow-card dark:shadow-none p-3"
                    >
                      <div className="flex items-start justify-between gap-3">
                        <div className="min-w-0">
                          <p className="truncate text-sm font-medium">{u.description}</p>
                          <p className="text-xs text-muted-foreground">
                            {formatDateBR(u.occurred_on)} · {u.category?.name ?? "Sem categoria"}
                          </p>
                        </div>
                        <p className="shrink-0 text-sm font-semibold tabular-nums">
                          {signedAmount(u.kind, u.amount_cents)}
                        </p>
                      </div>
                      <div className="flex flex-wrap gap-2" role="radiogroup" aria-label={`Ação para ${u.description}`}>
                        {(
                          [
                            ["keep", "Manter"],
                            ["delete", "Excluir"],
                            ["ignore", "Ignorar"],
                          ] as const
                        ).map(([value, label]) => (
                          <label
                            key={value}
                            className={`inline-flex h-11 items-center gap-2 rounded-lg border px-3 text-xs font-medium ${
                              action === value ? "border-brand bg-brand-soft" : "border-border"
                            } ${value === "delete" && !u.can_delete ? "cursor-not-allowed opacity-50" : ""}`}
                          >
                            <input
                              type="radio"
                              name={`ofx-action-${u.id}`}
                              value={value}
                              checked={action === value}
                              disabled={value === "delete" && !u.can_delete}
                              onChange={() => setDecision(u.id, value)}
                              aria-label={`${label} ${u.description}`}
                              className="accent-brand"
                            />
                            {label}
                          </label>
                        ))}
                      </div>
                      {!u.can_delete && u.delete_block_reason && (
                        <p className="text-xs text-muted-foreground">{u.delete_block_reason}</p>
                      )}
                    </li>
                  );
                })}
              </ul>
            </section>
          )}

          <p role="alert" data-testid="ofx-error" className="min-h-5 text-sm text-destructive">
            {error}
          </p>
          <div className="flex flex-col gap-2">
            <Button
              className="h-11 w-full"
              onClick={confirmImport}
              disabled={confirming}
            >
              {confirming
                ? "Gravando..."
                : `Confirmar importação${selectedCount > 0 ? ` (${selectedCount})` : ""}`}
            </Button>
            <Button variant="outline" className="h-11 w-full" onClick={resetAll} disabled={confirming}>
              Cancelar
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
