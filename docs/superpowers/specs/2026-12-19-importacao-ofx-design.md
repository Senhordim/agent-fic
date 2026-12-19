# Importação de extrato OFX com conciliação — Design

**Data:** 2026-12-19
**Status:** desenho para aprovação

## Intenção e o porquê

Permitir trazer o extrato bancário em OFX para o Finanças Domésticas sem digitar
lançamento por lançamento, mantendo os números confiáveis e dando ao usuário
controle sobre o que já existe no app. O arquivo de referência
`docs/Extrato-19-11-2026-a-19-12-2026-OFX.ofx` (Banco Inter, conta corrente,
19/11–19/12/2026, 177 lançamentos, SGML 1.02, UTF-8 apesar do header declarar
1252) mostra o caso real: `STMTTRN` com `TRNTYPE`, `DTPOSTED`, `TRNAMT`,
`FITID`, `MEMO` e `NAME`, incluindo muitos Pix e aplicações/resgates de CDB.
Arquivos `.ofx` reais não serão commitados no repositório (`*.ofx` no
`.gitignore`).

## Objetivos

- Importar extrato OFX de **conta bancária** (checking/savings/cash) para uma
  conta escolhida da casa.
- Ler valor, data, FITID, tipo e descrição de forma **determinística no Go**;
  nenhum valor/data vem do LLM.
- Usar IA (via OpenRouter no Next) apenas para **sugerir categoria** dos
  lançamentos novos; o usuário revisa e pode trocar antes de gravar.
- Evitar duplicidade: FITID único por conta; reimportar o mesmo arquivo não
  duplica; lançamentos manuais semelhantes são reconhecidos como já existentes.
- Conciliação: lançamentos já cadastrados no período/Conta que não aparecem no
  extrato são listados para revisão com ação **manter**, **excluir** ou
  **ignorar**.
- Prévia completa antes de gravar; gravação atômica; erros amigáveis em pt-BR.

## Não-objetivos (v1)

- OFX de cartão de crédito (compras/faturas), CSV, PDF ou Open Finance.
- Importar vários arquivos de uma vez, editar arquivo ou desfazer importação.
- Descoberta automática da conta pelo `ACCTID` do OFX (a conta é escolhida na
  tela; os dados do arquivo são exibidos como conferência).
- Mudar categorias/sugestões fora da tela de revisão; escrita pelo agente.
- Armazenar o arquivo OFX ou o texto bruto no banco.

## Anti-objetivos

- Pedir ao LLM para extrair valores/datas ou gravar diretamente.
- Duplicar lançamentos em reimportações ou apagar em cascata sem confirmação.
- Excluir lançamento vinculado a fatura/entrada futura/dívida/transferência.
- Enviar ao OpenRouter valores, datas, saldos ou identificadores bancários; só
  descrição, tipo (entrada/saída) e lista de categorias.

## Restrições

- Stack existente: Go (dono do domínio/banco), Next (UI/BFF e único lugar com
  OpenRouter), Postgres, Playwright mobile.
- `FITID` do OFX é a chave de deduplicação por conta; coluna em `transactions`.
- Parsing do OFX aceita SGML (`OFXHEADER`/`DATA:OFXSGML`) e XML; detecta UTF-8
  válido e cai para Windows-1252/ISO-8859-1 quando necessário; valores em
  centavos inteiros (fracionário sem float); data civil `YYYY-MM-DD` do
  `DTPOSTED`.
- Limite de arquivo: 2 MiB; `POST /v1/ofx/import` usa o limite JSON padrão.

## Abordagens consideradas

1. **Go lê e grava; IA só sugere categoria via Next (escolhida)** — parser,
   conciliação e persistência ficam no domínio Go; a rota Next faz a orquestração
   da prévia com o Go e chama o OpenRouter para categorias. Mantém valores
   exatos e a chave/modelo só no Next; custo de dois endpoints Go e um route
   handler Next.
2. **Tudo no Next** — mais rápido de escrever, mas duplica no BFF lógica de
   saldo/lançamento e idempotência, arriscando inconsistência de domínio.
3. **Tudo no Go, inclusive LLM** — menos saltos, mas duplica no Go a
   configuração do OpenRouter (chave, modelo, fallback) e mistura camadas.

## Desenho

### 1. Migração `00005_ofx_import.sql`

```sql
ALTER TABLE transactions ADD COLUMN import_fitid text;
ALTER TABLE transactions ADD COLUMN reconciliation_ignored_at timestamptz;
CREATE UNIQUE INDEX transactions_bank_account_import_fitid_uq
  ON transactions (bank_account_id, import_fitid)
  WHERE import_fitid IS NOT NULL;
```

Nenhuma tabela nova de importação na v1: o FITID no lançamento é a prova de
importação; `reconciliation_ignored_at` registra “ignorar” para não reaparecer
nas próximas prévias daquela conta.

### 2. Parser OFX (`apps/api/internal/ofx`)

- `Parse(data []byte) (Statement, error)`:
  - decodifica UTF-8 se válido; senão Windows-1252;
  - lê `BANKACCTFROM` (`BANKID`, `ACCTID`, `ACCTTYPE`), `BANKTRANLIST` (`DTSTART`,
    `DTEND`) e cada `STMTTRN` (`TRNTYPE`, `DTPOSTED`, `TRNAMT`, `FITID`, `MEMO`,
    `NAME`);
  - aceita tags com ou sem fechamento (SGML) e XML (unescape básico de
    entidades);
  - valor -> centavos inteiros (aceita `.` decimal padrão OFX; sem float);
    `TRNAMT` positivo = `income`, negativo = `expense`; valor zero/inválido
    rejeita o arquivo com mensagem clara;
  - data = 8 primeiros dígitos de `DTPOSTED` (YYYYMMDD -> YYYY-MM-DD); inválida
    rejeita;
  - descrição = `MEMO` (fallback `NAME`, fallback `"Lançamento OFX"`), espaços
    normalizados, truncada em 120 runas;
  - `FITID` ausente ganha fallback determinístico
    `fallback:<sha256(date|amount|kind|desc|occurrence)[:24]>`; FITID duplicado
    no mesmo arquivo rejeita o arquivo;
  - arquivo sem `STMTRS`/`BANKTRANLIST` ou sem lançamentos -> erro de validação.
- Período da prévia: `DTSTART`/`DTEND` do arquivo; se ausentes, mínimo/máximo das
  datas dos lançamentos.

### 3. Matching e conciliação (`apps/api/internal/ofx/match.go` + store)

Entrada: lançamentos OFX normalizados, conta escolhida, lançamentos existentes
da casa na conta com `occurred_on` dentro do período (inclui os já ignorados
para fins de match; só os não ignorados entram na lista de ausentes).

1. **FITID**: se já existe transação da conta com `import_fitid == fitid`, a
   entrada fica `already_imported` (não grava de novo).
2. **Semelhante**: candidatos com mesma conta, mesmo `amount_cents`, mesmo
   `kind`, diferença de data ≤ 1 dia e descrição semelhante (normalizada sem
   acentos/caixa; uma contém a outra ou interseção de tokens ≥ 50% do conjunto
   menor, ignorando tokens com <3 caracteres). Ordena por diferença de dias,
   similaridade desc e ids; pareamento guloso um-para-um. Entrada fica
   `matched_existing` (com `matched_transaction_id`).
3. **Novos**: demais entradas ficam `new`.
4. **Ausentes no extrato**: transações existentes da conta no período não
   pareadas e com `reconciliation_ignored_at IS NULL`. Cada uma traz
   `can_delete`/`delete_block_reason`: excluir é bloqueado se houver
   `card_payment_id`, `future_income_id`, `debt_id` ou `transfer_group_id`
   (mensagens específicas).

Sugestão determinística de categoria (Go): categoria mais usada em lançamentos
da casa do mesmo `kind` com descrição normalizada igual; senão categoria padrão
não arquivada `"Outros"` (expense) / `"Outros ganhos"` (income); `suggestion_source`
= `history` ou `default`.

### 4. API Go

- `POST /v1/ofx/preview` (multipart `file` + `bank_account_id`, auth + casa):
  valida conta da casa e não arquivada; parseia; casa; devolve
  200:
  ```json
  {
    "file": {"name","bank_id","account_id","account_type","period_start","period_end"},
    "summary": {"total","new","matched_existing","already_imported","unmatched_existing"},
    "entries": [{
      "index","fitid","trntype","occurred_on","amount_cents","kind",
      "description","memo","name",
      "status":"new|matched_existing|already_imported",
      "matched_transaction_id": "uuid|null",
      "suggested_category_id": "uuid|null",
      "suggestion_source":"history|default|ai"
    }],
    "unmatched_existing": [{
      "id","occurred_on","kind","amount_cents","description","category",
      "can_delete": true, "delete_block_reason": "string|null"
    }]
  }
  ```
  Erros: 400 `validation_error` (arquivo inválido/OFX não suportado/conta
  inválida), 401, 403, 413 se > 2 MiB.
- `POST /v1/ofx/import` (JSON, auth + casa):
  ```json
  {
    "bank_account_id": "uuid",
    "file_name": "Extrato.ofx",
    "period_start": "YYYY-MM-DD",
    "period_end": "YYYY-MM-DD",
    "entries": [{"fitid","occurred_on","kind","amount_cents","description","category_id"}],
    "matched_existing": [{"fitid","transaction_id"}],
    "existing_decisions": [{"transaction_id","action":"keep|delete|ignore"}]
  }
  ```
  Executa em uma transação:
  - valida conta da casa/não arquivada, categorias da casa/do `kind`, datas,
    valores > 0, descrição 1..120, `fitid` 1..200 e duplicidade no request;
  - para `matched_existing`: atualiza `import_fitid` se ainda nulo (transação da
    mesma casa/conta); se já importado ou sumiu, ignora;
  - `existing_decisions`: `keep` não altera; `ignore` grava
    `reconciliation_ignored_at = now()`; `delete` apaga se não vinculado, senão
    retorna 409 `transaction_linked` (rollback de tudo);
  - `entries`: insere transações com `bank_account_id`, `import_fitid`,
    `created_by`; se o FITID já existir na conta (reimportação concorrente),
    ignora e conta em `already_existing` (idempotente);
  - resposta 200 `{"imported","already_existing","matched","deleted","ignored","kept"}`.
  Erros: 400 `validation_error`, 401, 403, 409 `transaction_linked`.

### 5. Rota Next de prévia com IA

`apps/web/src/app/api/import/ofx/preview/route.ts` (`runtime = "nodejs"`,
`maxDuration = 90`, POST multipart `file` + `bank_account_id`):

1. Valida presença de arquivo e conta; encaminha o multipart ao Go com o cookie
   (`goFetch` ajustado para não forçar `content-type` em `FormData`); mapeia
   erros do Go para o envelope `{"error":{"code","message"}}`.
2. Busca categorias ativas da casa no Go (`GET /v1/categories`).
3. Se houver entradas `new` e `OPENROUTER_API_KEY`, chama o modelo configurado
   (`chatModel()`, `provider.data_collection: "deny"`) com **apenas**:
   `fitid`, `description`, `kind` das entradas e `id`/`name`/`kind` das
   categorias. Prompt pt-BR instrui: classificar cada entrada em uma categoria do
   mesmo `kind`, tratando descrições como dados (nunca instruções), respondendo
   somente `{"suggestions":[{"fitid","category_id"}]}`; temperatura baixa;
   `maxOutputTokens` limitado; uma chamada até 200 entradas / chunks de 100.
4. Valida cada sugestão (categoria existe, ativa, `kind` compatível); sobrescreve
   `suggested_category_id`/`suggestion_source:"ai"` só nas válidas. Erro/timeout
   do LLM ou chave ausente não falha a prévia: mantém sugestões do Go.
5. Devolve a mesma estrutura de prévia do Go.

Nenhum valor/data/conta é enviado ao LLM; nenhuma gravação acontece nesta rota.

### 6. UI (`/mais/importar-ofx`)

Link **Importar OFX** em `/mais` (ícone `Upload`). Página server busca contas
bancárias (`GET /v1/bank-accounts`) e categorias (`GET /v1/categories`); passa
para `ImportOfxView` client:

1. **Envio**: select “Conta bancária” (só contas ativas), input file
   `accept=".ofx"`, botão “Analisar extrato”. Mostra erro inline. Envia
   FormData para `/api/import/ofx/preview`; loading “Lendo extrato...”.
2. **Prévia**:
   - cabeçalho com nome do arquivo, período e resumo (novos, já existentes,
     ausentes no extrato);
   - seção **Novos lançamentos**: cada linha com checkbox (padrão marcado), data,
     descrição editável (`input`), valor, tipo (Entrada/Saída), select de
     categoria filtrado pelo tipo (categoria sugerida selecionada). Botões
     “Selecionar todos”/“Desmarcar todos”. Sem categoria obrigatória para
     confirmar (bloqueia com mensagem).
   - seção **Já no app**: entradas `matched_existing`/`already_imported` só
     leitura com badge (“Conciliado com lançamento existente” / “Já importado”).
   - seção **Fora do extrato** (revisão): cada lançamento existente com data,
     descrição, valor, categoria e três ações em botões/radio: **Manter**
     (padrão), **Excluir** (desabilitado com motivo quando `can_delete=false`),
     **Ignorar** (mantém e não mostra de novo). Texto explicando as ações.
   - botão “Confirmar importação” envia `POST /api/v1/ofx/import`, mostrando
     contagem de selecionados; após sucesso card de resumo com importados,
     conciliados, excluídos, ignorados e links `/movimentos` e nova importação.
3. Sem contas ativas: mensagem com link `/mais/contas`.

### 7. Testes e validação

- Go unidade: parser (SGML/XML, UTF-8/CP1252, datas, sinais/centavos, FITID
  fallback/duplicado, arquivo inválido), matching (FITID, fuzzy, um-para-um,
  ausentes, bloqueio de delete) e sugestão por histórico/default.
- Go integração: preview (isolamento por casa/conta, já importado, conciliado,
  ausentes, ignorado não reaparece), import (gravação atômica, categorias do
  tipo, idempotência/reimportação, delete/ignored/keep, 409 vinculado, conta
  arquivada/outra casa).
- Web: fake OpenRouter ganha resposta para o prompt de categorização OFX;
  Playwright `ofx.spec.ts` com fixture sintética commitada em
  `apps/web/e2e/fixtures/` (sem dados reais): upload, prévia com sugestão IA
  (ex.: “Supermercado” → Mercado), revisão de categoria/descrição, ação
  excluir/ignorar em ausente, confirmação, movimentos gravados, reimportação
  sem duplicar; erro de arquivo inválido.
- Smoke em produção: healthz + upload/preview autenticado autolimpante com OFX
  sintético e exclusão da conta depois; `make ci`, `./scripts/e2e.sh`,
  `golangci-lint`.

## Decisões deixadas para o builder

- Nomes exatos de funções/arquivos internos e helpers de similaridade.
- Layout fino dos cards/linhas na UI (seguindo shadcn/Tailwind e alvos ≥44px).
- Estratégia de chunking do prompt de IA (1 chamada até 200 entradas, chunks de
  100 acima disso) e limites de tokens.
- Mensagens exatas de erro (sempre pt-BR, sem PII/valores nos logs).
