package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/testutil"
)

const testOFXFile = `OFXHEADER:100
DATA:OFXSGML
VERSION:102
ENCODING:USASCII
CHARSET:1252

<OFX>
<BANKMSGSRSV1>
<STMTTRNRS>
<STMTRS>
<CURDEF>BRL</CURDEF>
<BANKACCTFROM>
<BANKID>077</BANKID>
<ACCTID>1234567</ACCTID>
<ACCTTYPE>CHECKING</ACCTTYPE>
</BANKACCTFROM>
<BANKTRANLIST>
<DTSTART>20261201</DTSTART>
<DTEND>20261215</DTEND>
<STMTTRN>
<TRNTYPE>CREDIT
<DTPOSTED>20261201
<TRNAMT>2500.00
<FITID>SYN001
<MEMO>Pix recebido: Salario ACME
</STMTTRN>
<STMTTRN>
<TRNTYPE>PAYMENT
<DTPOSTED>20261205
<TRNAMT>-85.00
<FITID>SYN002
<MEMO>Compra no debito: Supermercado Baratao
</STMTTRN>
<STMTTRN>
<TRNTYPE>PAYMENT
<DTPOSTED>20261210
<TRNAMT>-20.00
<FITID>SYN003
<MEMO>Pix enviado: Uber do Brasil
</STMTTRN>
<STMTTRN>
<TRNTYPE>PAYMENT
<DTPOSTED>20261212
<TRNAMT>-30.00
<FITID>SYN004
<MEMO>Pix enviado: Cine Palato
</STMTTRN>
</BANKTRANLIST>
</STMTRS>
</STMTTRNRS>
</BANKMSGSRSV1>
</OFX>`

type ofxFileDTO struct {
	Name        string `json:"name"`
	BankID      string `json:"bank_id"`
	AccountID   string `json:"account_id"`
	AccountType string `json:"account_type"`
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
}

type ofxSummaryDTO struct {
	Total             int `json:"total"`
	New               int `json:"new"`
	MatchedExisting   int `json:"matched_existing"`
	AlreadyImported   int `json:"already_imported"`
	UnmatchedExisting int `json:"unmatched_existing"`
}

type ofxEntryDTO struct {
	Index                int     `json:"index"`
	FitID                string  `json:"fitid"`
	TRNType              string  `json:"trntype"`
	OccurredOn           string  `json:"occurred_on"`
	AmountCents          int64   `json:"amount_cents"`
	Kind                 string  `json:"kind"`
	Description          string  `json:"description"`
	Memo                 string  `json:"memo"`
	Name                 string  `json:"name"`
	Status               string  `json:"status"`
	MatchedTransactionID *string `json:"matched_transaction_id"`
	SuggestedCategoryID  *string `json:"suggested_category_id"`
	SuggestionSource     string  `json:"suggestion_source"`
}

type ofxUnmatchedDTO struct {
	ID                string         `json:"id"`
	OccurredOn        string         `json:"occurred_on"`
	Kind              string         `json:"kind"`
	AmountCents       int64          `json:"amount_cents"`
	Description       string         `json:"description"`
	Category          map[string]any `json:"category"`
	CanDelete         bool           `json:"can_delete"`
	DeleteBlockReason *string        `json:"delete_block_reason"`
}

type ofxPreviewDTO struct {
	File              ofxFileDTO        `json:"file"`
	Summary           ofxSummaryDTO     `json:"summary"`
	Entries           []ofxEntryDTO     `json:"entries"`
	UnmatchedExisting []ofxUnmatchedDTO `json:"unmatched_existing"`
}

type ofxImportResultDTO struct {
	Imported        int `json:"imported"`
	AlreadyExisting int `json:"already_existing"`
	Matched         int `json:"matched"`
	Deleted         int `json:"deleted"`
	Ignored         int `json:"ignored"`
	Kept            int `json:"kept"`
}

func doOFXMultipart(t *testing.T, h http.Handler, path, accountID, fileName string, file []byte, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if accountID != "" {
		if err := mw.WriteField("bank_account_id", accountID); err != nil {
			t.Fatalf("write field: %v", err)
		}
	}
	if fileName != "" {
		fw, err := mw.CreateFormFile("file", fileName)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := fw.Write(file); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func previewOFX(t *testing.T, h http.Handler, cookie *http.Cookie, accountID string, file []byte) ofxPreviewDTO {
	t.Helper()
	rec := doOFXMultipart(t, h, "/v1/ofx/preview", accountID, "extrato.ofx", file, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("preview = %d %s", rec.Code, rec.Body.String())
	}
	var out ofxPreviewDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode preview: %v", err)
	}
	return out
}

func TestOFXPreview(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookieA, _ := registerUser(t, h, "ana@example.com")
	houseA, _ := createHousehold(t, h, cookieA, "Casa A")
	acc := createAccountAPI(t, h, cookieA, map[string]any{"name": "Inter", "type": "checking"})
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")
	accB := createAccountAPI(t, h, cookieB, map[string]any{"name": "Inter B", "type": "checking"})

	mercado := categoryIDByName(t, h, cookieA, "Mercado", "expense")
	saude := categoryIDByName(t, h, cookieA, "Saúde", "expense")
	transporte := categoryIDByName(t, h, cookieA, "Transporte", "expense")
	lazer := categoryIDByName(t, h, cookieA, "Lazer", "expense")

	super := createTxAPI(t, h, cookieA, map[string]any{
		"kind": "expense", "amount_cents": 8500, "occurred_on": "2026-12-05",
		"description": "Supermercado Baratao", "category_id": mercado, "bank_account_id": acc.ID,
	})
	createTxAPI(t, h, cookieA, map[string]any{
		"kind": "expense", "amount_cents": 2000, "occurred_on": "2026-11-30",
		"description": "Pix enviado: Uber do Brasil", "category_id": transporte, "bank_account_id": acc.ID,
	})
	farmacia := createTxAPI(t, h, cookieA, map[string]any{
		"kind": "expense", "amount_cents": 1234, "occurred_on": "2026-12-07",
		"description": "Farmácia", "category_id": saude, "bank_account_id": acc.ID,
	})
	ignorada := createTxAPI(t, h, cookieA, map[string]any{
		"kind": "expense", "amount_cents": 500, "occurred_on": "2026-12-08",
		"description": "Ignorada", "category_id": lazer, "bank_account_id": acc.ID,
	})
	if _, err := pool.Exec(context.Background(),
		`UPDATE transactions SET reconciliation_ignored_at = $2 WHERE id = $1`, mustUUID(t, ignorada.ID), fixedNow()); err != nil {
		t.Fatalf("ignorar tx: %v", err)
	}
	vinculada := createTxAPI(t, h, cookieA, map[string]any{
		"kind": "expense", "amount_cents": 700, "occurred_on": "2026-12-09",
		"description": "Vinculada", "category_id": lazer, "bank_account_id": acc.ID,
	})
	debt := createDebtAPI(t, h, cookieA, map[string]any{"name": "Dívida", "kind": "loan", "outstanding_balance_cents": 1000})
	if _, err := pool.Exec(context.Background(),
		`UPDATE transactions SET debt_id = $2 WHERE id = $1`, mustUUID(t, vinculada.ID), mustUUID(t, debt.ID)); err != nil {
		t.Fatalf("vincular dívida: %v", err)
	}
	// Já importada com FITID SYN004 (não deve duplicar nem aparecer como ausente).
	importada := createTxAPI(t, h, cookieA, map[string]any{
		"kind": "expense", "amount_cents": 3000, "occurred_on": "2026-12-12",
		"description": "Cine Palato", "category_id": lazer, "bank_account_id": acc.ID,
	})
	if _, err := pool.Exec(context.Background(),
		`UPDATE transactions SET import_fitid = 'SYN004' WHERE id = $1`, mustUUID(t, importada.ID)); err != nil {
		t.Fatalf("marcar importada: %v", err)
	}
	// Transferência existente no período deve ser bloqueada para exclusão.
	transfer := createTxAPI(t, h, cookieA, map[string]any{
		"kind": "expense", "amount_cents": 400, "occurred_on": "2026-12-11",
		"description": "Transferência", "category_id": lazer, "bank_account_id": acc.ID,
	})
	transferGroup := uuid.New()
	if _, err := pool.Exec(context.Background(),
		`UPDATE transactions SET transfer_group_id = $2 WHERE id = $1`, mustUUID(t, transfer.ID), transferGroup); err != nil {
		t.Fatalf("marcar transferência: %v", err)
	}

	out := previewOFX(t, h, cookieA, acc.ID, []byte(testOFXFile))
	if out.File.Name != "extrato.ofx" || out.File.BankID != "077" || out.File.AccountID != "1234567" ||
		out.File.AccountType != "CHECKING" || out.File.PeriodStart != "2026-12-01" || out.File.PeriodEnd != "2026-12-15" {
		t.Errorf("file = %+v", out.File)
	}
	if out.Summary.Total != 4 || out.Summary.New != 2 || out.Summary.MatchedExisting != 1 ||
		out.Summary.AlreadyImported != 1 || out.Summary.UnmatchedExisting != 3 {
		t.Errorf("summary = %+v", out.Summary)
	}
	byFit := map[string]ofxEntryDTO{}
	for _, e := range out.Entries {
		byFit[e.FitID] = e
	}
	if e := byFit["SYN001"]; e.Status != "new" || e.Kind != "income" || e.AmountCents != 250000 ||
		e.SuggestionSource != "default" || e.SuggestedCategoryID == nil {
		t.Errorf("SYN001 = %+v", e)
	}
	if e := byFit["SYN002"]; e.Status != "matched_existing" || e.MatchedTransactionID == nil || *e.MatchedTransactionID != super.ID {
		t.Errorf("SYN002 = %+v, want matched %s", e, super.ID)
	}
	if e := byFit["SYN003"]; e.Status != "new" || e.SuggestionSource != "history" || e.SuggestedCategoryID == nil || *e.SuggestedCategoryID != transporte {
		t.Errorf("SYN003 = %+v, want history %s", e, transporte)
	}
	if e := byFit["SYN004"]; e.Status != "already_imported" {
		t.Errorf("SYN004 = %+v, want already_imported", e)
	}
	if len(out.UnmatchedExisting) != 3 {
		t.Fatalf("unmatched_existing = %d, want 3: %+v", len(out.UnmatchedExisting), out.UnmatchedExisting)
	}
	unmatched := map[string]ofxUnmatchedDTO{}
	for _, u := range out.UnmatchedExisting {
		unmatched[u.ID] = u
	}
	if u, ok := unmatched[farmacia.ID]; !ok || !u.CanDelete || u.DeleteBlockReason != nil ||
		u.Category["name"] != "Saúde" || u.OccurredOn != "2026-12-07" || u.AmountCents != 1234 {
		t.Errorf("Farmácia unmatched = %+v", u)
	}
	if u, ok := unmatched[vinculada.ID]; !ok || u.CanDelete || u.DeleteBlockReason == nil ||
		!strings.Contains(*u.DeleteBlockReason, "dívida") {
		t.Errorf("Vinculada unmatched = %+v", u)
	}
	if u, ok := unmatched[transfer.ID]; !ok || u.CanDelete || u.DeleteBlockReason == nil ||
		!strings.Contains(*u.DeleteBlockReason, "transferência") {
		t.Errorf("Transferência unmatched = %+v", u)
	}
	if _, ok := unmatched[ignorada.ID]; ok {
		t.Errorf("lançamento ignorado não deveria aparecer em unmatched_existing")
	}
	if _, ok := unmatched[importada.ID]; ok {
		t.Errorf("lançamento já importado não deveria aparecer como ausente")
	}

	// Erros de prévia.
	if rec := doOFXMultipart(t, h, "/v1/ofx/preview", accB.ID, "extrato.ofx", []byte(testOFXFile), cookieA); rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
		t.Errorf("conta de outra casa = %d %s, want 400", rec.Code, rec.Body.String())
	}
	if rec := doOFXMultipart(t, h, "/v1/ofx/preview", acc.ID, "invalido.ofx", []byte("não é ofx"), cookieA); rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
		t.Errorf("arquivo inválido = %d %s, want 400", rec.Code, rec.Body.String())
	}
	if rec := doOFXMultipart(t, h, "/v1/ofx/preview", acc.ID, "", nil, cookieA); rec.Code != http.StatusBadRequest {
		t.Errorf("sem arquivo = %d, want 400", rec.Code)
	}
	big := make([]byte, 2*1024*1024+10)
	if rec := doOFXMultipart(t, h, "/v1/ofx/preview", acc.ID, "grande.ofx", big, cookieA); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("arquivo grande = %d, want 413", rec.Code)
	}
	if rec := doOFXMultipart(t, h, "/v1/ofx/preview", acc.ID, "extrato.ofx", []byte(testOFXFile), nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("sem cookie = %d, want 401", rec.Code)
	}
	cookieNoHouse, _ := registerUser(t, h, "semcasa@example.com")
	if rec := doOFXMultipart(t, h, "/v1/ofx/preview", acc.ID, "extrato.ofx", []byte(testOFXFile), cookieNoHouse); rec.Code != http.StatusForbidden {
		t.Errorf("sem casa = %d, want 403", rec.Code)
	}
	// Conta arquivada.
	archived := createAccountAPI(t, h, cookieA, map[string]any{"name": "Arquivada", "type": "checking"})
	if _, err := pool.Exec(context.Background(), `UPDATE bank_accounts SET archived_at = $2 WHERE id = $1`, mustUUID(t, archived.ID), fixedNow()); err != nil {
		t.Fatalf("arquivar conta: %v", err)
	}
	if rec := doOFXMultipart(t, h, "/v1/ofx/preview", archived.ID, "extrato.ofx", []byte(testOFXFile), cookieA); rec.Code != http.StatusBadRequest {
		t.Errorf("conta arquivada = %d, want 400", rec.Code)
	}
	_ = houseA
}

func TestOFXImportApplyAndIdempotent(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Inter", "type": "checking"})

	salario := categoryIDByName(t, h, cookie, "Salário", "income")
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	saude := categoryIDByName(t, h, cookie, "Saúde", "expense")
	lazer := categoryIDByName(t, h, cookie, "Lazer", "expense")
	transporte := categoryIDByName(t, h, cookie, "Transporte", "expense")

	super := createTxAPI(t, h, cookie, map[string]any{
		"kind": "expense", "amount_cents": 8500, "occurred_on": "2026-12-05",
		"description": "Supermercado Baratao", "category_id": mercado, "bank_account_id": acc.ID,
	})
	farmacia := createTxAPI(t, h, cookie, map[string]any{
		"kind": "expense", "amount_cents": 1234, "occurred_on": "2026-12-07",
		"description": "Farmácia", "category_id": saude, "bank_account_id": acc.ID,
	})
	lanche := createTxAPI(t, h, cookie, map[string]any{
		"kind": "expense", "amount_cents": 2000, "occurred_on": "2026-12-08",
		"description": "Lanche", "category_id": lazer, "bank_account_id": acc.ID,
	})
	manter := createTxAPI(t, h, cookie, map[string]any{
		"kind": "expense", "amount_cents": 3000, "occurred_on": "2026-12-09",
		"description": "Mercado bairro", "category_id": mercado, "bank_account_id": acc.ID,
	})
	vinculada := createTxAPI(t, h, cookie, map[string]any{
		"kind": "expense", "amount_cents": 700, "occurred_on": "2026-12-10",
		"description": "Vinculada", "category_id": mercado, "bank_account_id": acc.ID,
	})
	debt := createDebtAPI(t, h, cookie, map[string]any{"name": "Dívida", "kind": "loan", "outstanding_balance_cents": 1000})
	if _, err := pool.Exec(context.Background(), `UPDATE transactions SET debt_id = $2 WHERE id = $1`, mustUUID(t, vinculada.ID), mustUUID(t, debt.ID)); err != nil {
		t.Fatalf("vincular: %v", err)
	}

	body := map[string]any{
		"bank_account_id": acc.ID,
		"file_name":       "extrato.ofx",
		"period_start":    "2026-12-01",
		"period_end":      "2026-12-15",
		"entries": []map[string]any{
			{"fitid": "SYN001", "occurred_on": "2026-12-01", "kind": "income", "amount_cents": 250000, "description": "Pix recebido: Salario ACME", "category_id": salario},
			{"fitid": "SYN003", "occurred_on": "2026-12-10", "kind": "expense", "amount_cents": 2000, "description": "Pix enviado: Uber do Brasil", "category_id": transporte},
			{"fitid": "SYN004", "occurred_on": "2026-12-12", "kind": "expense", "amount_cents": 3000, "description": "Pix enviado: Cine Palato", "category_id": lazer},
		},
		"matched_existing": []map[string]any{{"fitid": "SYN002", "transaction_id": super.ID}},
		"existing_decisions": []map[string]any{
			{"transaction_id": farmacia.ID, "action": "delete"},
			{"transaction_id": lanche.ID, "action": "ignore"},
			{"transaction_id": manter.ID, "action": "keep"},
		},
	}
	rec, _ := do(t, h, http.MethodPost, "/v1/ofx/import", body, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("import = %d %s", rec.Code, rec.Body.String())
	}
	var res ofxImportResultDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res.Imported != 3 || res.AlreadyExisting != 0 || res.Matched != 1 || res.Deleted != 1 || res.Ignored != 1 || res.Kept != 1 {
		t.Errorf("result = %+v", res)
	}

	var fitid string
	_ = pool.QueryRow(context.Background(), `SELECT import_fitid FROM transactions WHERE id = $1`, mustUUID(t, super.ID)).Scan(&fitid)
	if fitid != "SYN002" {
		t.Errorf("import_fitid do conciliado = %q, want SYN002", fitid)
	}
	var count int
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM transactions WHERE bank_account_id = $1 AND import_fitid IN ('SYN001','SYN003','SYN004')`, mustUUID(t, acc.ID)).Scan(&count)
	if count != 3 {
		t.Errorf("importadas = %d, want 3", count)
	}
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM transactions WHERE id = $1`, mustUUID(t, farmacia.ID)).Scan(&count)
	if count != 0 {
		t.Errorf("Farmácia deveria ter sido excluída")
	}
	var ignoredAt *time.Time
	_ = pool.QueryRow(context.Background(), `SELECT reconciliation_ignored_at FROM transactions WHERE id = $1`, mustUUID(t, lanche.ID)).Scan(&ignoredAt)
	if ignoredAt == nil {
		t.Errorf("Lanche deveria estar ignorado")
	}
	_ = pool.QueryRow(context.Background(), `SELECT reconciliation_ignored_at FROM transactions WHERE id = $1`, mustUUID(t, manter.ID)).Scan(&ignoredAt)
	if ignoredAt != nil {
		t.Errorf("Manter não deveria marcar ignored")
	}
	var kind, catID string
	_ = pool.QueryRow(context.Background(), `SELECT kind, category_id::text FROM transactions WHERE bank_account_id = $1 AND import_fitid = 'SYN001'`, mustUUID(t, acc.ID)).Scan(&kind, &catID)
	if kind != "income" || catID != salario {
		t.Errorf("SYN001 gravada kind=%q category=%q", kind, catID)
	}

	// Reaplicar apenas as entradas (idempotente por FITID).
	retry := map[string]any{
		"bank_account_id": acc.ID, "file_name": "extrato.ofx",
		"period_start": "2026-12-01", "period_end": "2026-12-15",
		"entries": body["entries"],
	}
	rec2, _ := do(t, h, http.MethodPost, "/v1/ofx/import", retry, cookie)
	if rec2.Code != http.StatusOK {
		t.Fatalf("reimport = %d %s", rec2.Code, rec2.Body.String())
	}
	_ = json.Unmarshal(rec2.Body.Bytes(), &res)
	if res.Imported != 0 || res.AlreadyExisting != 3 {
		t.Errorf("reimport result = %+v, want imported=0 already_existing=3", res)
	}
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM transactions WHERE bank_account_id = $1 AND import_fitid IN ('SYN001','SYN003','SYN004')`, mustUUID(t, acc.ID)).Scan(&count)
	if count != 3 {
		t.Errorf("após reimport, importadas = %d, want 3", count)
	}

	// Delete vinculado retorna 409 e faz rollback das entradas.
	badBody := map[string]any{
		"bank_account_id": acc.ID, "file_name": "extrato.ofx",
		"period_start": "2026-12-01", "period_end": "2026-12-15",
		"entries": []map[string]any{
			{"fitid": "SYN999", "occurred_on": "2026-12-13", "kind": "expense", "amount_cents": 100, "description": "Nova", "category_id": mercado},
		},
		"existing_decisions": []map[string]any{{"transaction_id": vinculada.ID, "action": "delete"}},
	}
	recBad, _ := do(t, h, http.MethodPost, "/v1/ofx/import", badBody, cookie)
	if recBad.Code != http.StatusConflict || errorCode(t, recBad) != "transaction_linked" {
		t.Errorf("delete vinculado = %d %s, want 409 transaction_linked", recBad.Code, recBad.Body.String())
	}
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM transactions WHERE bank_account_id = $1 AND import_fitid = 'SYN999'`, mustUUID(t, acc.ID)).Scan(&count)
	if count != 0 {
		t.Errorf("rollback falhou: SYN999 foi inserida")
	}

	// Validações.
	badCases := []map[string]any{
		{"bank_account_id": acc.ID, "entries": []map[string]any{{"fitid": "X", "occurred_on": "2026-12-01", "kind": "expense", "amount_cents": 100, "description": "X", "category_id": salario}}},
		{"bank_account_id": acc.ID, "entries": []map[string]any{
			{"fitid": "DUP", "occurred_on": "2026-12-01", "kind": "expense", "amount_cents": 100, "description": "A", "category_id": mercado},
			{"fitid": "DUP", "occurred_on": "2026-12-02", "kind": "expense", "amount_cents": 100, "description": "B", "category_id": mercado},
		}},
		{"bank_account_id": acc.ID, "entries": []map[string]any{{"fitid": "X", "occurred_on": "2026-12-01", "kind": "expense", "amount_cents": 0, "description": "X", "category_id": mercado}}},
		{"bank_account_id": acc.ID, "existing_decisions": []map[string]any{{"transaction_id": manter.ID, "action": "invalid"}}},
	}
	for i, b := range badCases {
		rec, _ := do(t, h, http.MethodPost, "/v1/ofx/import", b, cookie)
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
			t.Errorf("bad case %d = %d %s, want 400 validation_error", i, rec.Code, rec.Body.String())
		}
	}
}

func TestOFXImportValidationAndIsolation(t *testing.T) {
	pool := testutil.NewTestPool(t)
	s := NewServer(testCfg(), pool)
	s.now = fixedNow
	h := s.Handler()
	cookie, _ := registerUser(t, h, "ana@example.com")
	createHousehold(t, h, cookie, "Casa A")
	acc := createAccountAPI(t, h, cookie, map[string]any{"name": "Inter", "type": "checking"})
	mercado := categoryIDByName(t, h, cookie, "Mercado", "expense")
	salario := categoryIDByName(t, h, cookie, "Salário", "income")

	if rec, _ := do(t, h, http.MethodPost, "/v1/ofx/import", map[string]any{}); rec.Code != http.StatusUnauthorized {
		t.Errorf("sem cookie = %d, want 401", rec.Code)
	}
	cookieNoHouse, _ := registerUser(t, h, "semcasa@example.com")
	valid := map[string]any{
		"bank_account_id": acc.ID,
		"entries":         []map[string]any{{"fitid": "A", "occurred_on": "2026-12-01", "kind": "expense", "amount_cents": 100, "description": "X", "category_id": mercado}},
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/ofx/import", valid, cookieNoHouse); rec.Code != http.StatusForbidden {
		t.Errorf("sem casa = %d, want 403", rec.Code)
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/ofx/import", "not json", cookie); rec.Code != http.StatusBadRequest {
		t.Errorf("json inválido = %d, want 400", rec.Code)
	}

	// Conta de outra casa.
	cookieB, _ := registerUser(t, h, "bia@example.com")
	createHousehold(t, h, cookieB, "Casa B")
	accB := createAccountAPI(t, h, cookieB, map[string]any{"name": "Outra", "type": "checking"})
	other := map[string]any{
		"bank_account_id": accB.ID,
		"entries":         valid["entries"],
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/ofx/import", other, cookie); rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
		t.Errorf("conta de outra casa = %d %s, want 400", rec.Code, rec.Body.String())
	}

	// Categoria arquivada e categoria de outra casa.
	custom := createCategoryAPI(t, h, cookie, "Custom", "expense")
	if _, err := pool.Exec(context.Background(), `UPDATE categories SET archived_at = $2 WHERE id = $1`, mustUUID(t, custom.ID), fixedNow()); err != nil {
		t.Fatalf("arquivar categoria: %v", err)
	}
	archivedCat := map[string]any{
		"bank_account_id": acc.ID,
		"entries":         []map[string]any{{"fitid": "B", "occurred_on": "2026-12-01", "kind": "expense", "amount_cents": 100, "description": "X", "category_id": custom.ID}},
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/ofx/import", archivedCat, cookie); rec.Code != http.StatusBadRequest {
		t.Errorf("categoria arquivada = %d, want 400", rec.Code)
	}
	catB := createCategoryAPI(t, h, cookieB, "Cat B", "expense")
	otherCat := map[string]any{
		"bank_account_id": acc.ID,
		"entries":         []map[string]any{{"fitid": "C", "occurred_on": "2026-12-01", "kind": "expense", "amount_cents": 100, "description": "X", "category_id": catB.ID}},
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/ofx/import", otherCat, cookie); rec.Code != http.StatusBadRequest {
		t.Errorf("categoria de outra casa = %d, want 400", rec.Code)
	}
	// Categoria de income em entry expense (já coberto acima? salário)
	kindMismatch := map[string]any{
		"bank_account_id": acc.ID,
		"entries":         []map[string]any{{"fitid": "D", "occurred_on": "2026-12-01", "kind": "expense", "amount_cents": 100, "description": "X", "category_id": salario}},
	}
	if rec, _ := do(t, h, http.MethodPost, "/v1/ofx/import", kindMismatch, cookie); rec.Code != http.StatusBadRequest {
		t.Errorf("kind mismatch = %d, want 400", rec.Code)
	}
}
