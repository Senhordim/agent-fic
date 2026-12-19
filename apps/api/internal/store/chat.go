package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
)

type ChatThread struct {
	ID          uuid.UUID
	HouseholdID uuid.UUID
	UserID      uuid.UUID
	Title       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ChatMessage struct {
	MessageID string
	Role      string
	Parts     json.RawMessage
	Seq       int
}

type ChatMessageInput struct {
	MessageID string
	Role      string
	Parts     json.RawMessage
}

const defaultThreadTitle = "Nova conversa"

func scanThread(row pgx.Row) (ChatThread, error) {
	var t ChatThread
	err := row.Scan(&t.ID, &t.HouseholdID, &t.UserID, &t.Title, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

func CreateChatThread(ctx context.Context, pool *pgxpool.Pool, householdID, userID uuid.UUID, title string, now time.Time) (ChatThread, error) {
	if title == "" {
		title = defaultThreadTitle
	}
	t := ChatThread{
		ID: uuid.New(), HouseholdID: householdID, UserID: userID, Title: title,
		CreatedAt: now.UTC(), UpdatedAt: now.UTC(),
	}
	_, err := pool.Exec(ctx,
		`INSERT INTO chat_threads (id, household_id, user_id, title, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$5)`,
		t.ID, t.HouseholdID, t.UserID, t.Title, t.CreatedAt)
	if err != nil {
		return ChatThread{}, err
	}
	return t, nil
}

func GetChatThread(ctx context.Context, pool *pgxpool.Pool, householdID, userID, id uuid.UUID) (ChatThread, error) {
	t, err := scanThread(pool.QueryRow(ctx,
		`SELECT id, household_id, user_id, title, created_at, updated_at FROM chat_threads
		  WHERE id = $1 AND household_id = $2 AND user_id = $3`, id, householdID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return ChatThread{}, ErrNotFound
	}
	return t, err
}

func ListChatThreads(ctx context.Context, pool *pgxpool.Pool, householdID, userID uuid.UUID) ([]ChatThread, error) {
	rows, err := pool.Query(ctx,
		`SELECT id, household_id, user_id, title, created_at, updated_at FROM chat_threads
		  WHERE household_id = $1 AND user_id = $2 ORDER BY updated_at DESC, id DESC`, householdID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ChatThread, 0)
	for rows.Next() {
		t, err := scanThread(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func UpdateChatThreadTitle(ctx context.Context, pool *pgxpool.Pool, householdID, userID, id uuid.UUID, title string, now time.Time) (ChatThread, error) {
	ct, err := pool.Exec(ctx,
		`UPDATE chat_threads SET title = $4, updated_at = $5 WHERE id = $1 AND household_id = $2 AND user_id = $3`,
		id, householdID, userID, title, now.UTC())
	if err != nil {
		return ChatThread{}, err
	}
	if ct.RowsAffected() == 0 {
		return ChatThread{}, ErrNotFound
	}
	return GetChatThread(ctx, pool, householdID, userID, id)
}

func DeleteChatThread(ctx context.Context, pool *pgxpool.Pool, householdID, userID, id uuid.UUID) error {
	ct, err := pool.Exec(ctx, `DELETE FROM chat_threads WHERE id = $1 AND household_id = $2 AND user_id = $3`, id, householdID, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func ListChatMessages(ctx context.Context, pool *pgxpool.Pool, threadID uuid.UUID) ([]ChatMessage, error) {
	rows, err := pool.Query(ctx,
		`SELECT message_id, role, parts, seq FROM chat_messages WHERE thread_id = $1 ORDER BY seq ASC, id ASC`, threadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ChatMessage, 0)
	for rows.Next() {
		var m ChatMessage
		var parts []byte
		if err := rows.Scan(&m.MessageID, &m.Role, &parts, &m.Seq); err != nil {
			return nil, err
		}
		m.Parts = json.RawMessage(parts)
		out = append(out, m)
	}
	return out, rows.Err()
}

// PutChatMessages faz upsert idempotente das mensagens (por thread+message_id),
// atualiza updated_at e define o título automático se ainda for o padrão.
func PutChatMessages(ctx context.Context, pool *pgxpool.Pool, householdID, userID, threadID uuid.UUID, msgs []ChatMessageInput, now time.Time) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var title string
	err = tx.QueryRow(ctx,
		`SELECT title FROM chat_threads WHERE id = $1 AND household_id = $2 AND user_id = $3 FOR UPDATE`,
		threadID, householdID, userID).Scan(&title)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}

	existingSeq := map[string]int{}
	nextSeq := 0
	seqRows, err := tx.Query(ctx, `SELECT message_id, seq FROM chat_messages WHERE thread_id = $1 ORDER BY seq`, threadID)
	if err != nil {
		return 0, err
	}
	for seqRows.Next() {
		var mid string
		var seq int
		if err := seqRows.Scan(&mid, &seq); err != nil {
			seqRows.Close()
			return 0, err
		}
		existingSeq[mid] = seq
		if seq >= nextSeq {
			nextSeq = seq + 1
		}
	}
	if err := seqRows.Err(); err != nil {
		seqRows.Close()
		return 0, err
	}
	seqRows.Close()

	for _, m := range msgs {
		seq, exists := existingSeq[m.MessageID]
		if !exists {
			seq = nextSeq
			nextSeq++
			existingSeq[m.MessageID] = seq
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO chat_messages (id, thread_id, message_id, seq, role, parts)
			 VALUES ($1,$2,$3,$4,$5,$6)
			 ON CONFLICT (thread_id, message_id) DO UPDATE
			   SET role = EXCLUDED.role, parts = EXCLUDED.parts`,
			uuid.New(), threadID, m.MessageID, seq, m.Role, []byte(m.Parts)); err != nil {
			return 0, err
		}
	}

	newTitle := title
	if title == defaultThreadTitle {
		if derived := deriveThreadTitle(msgs); derived != "" {
			newTitle = derived
		}
	}
	if _, err := tx.Exec(ctx,
		`UPDATE chat_threads SET title = $2, updated_at = $3 WHERE id = $1`, threadID, newTitle, now.UTC()); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(msgs), nil
}

func messageTexts(m ChatMessageInput) []string {
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(m.Parts, &parts) != nil {
		return nil
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p.Type != "text" {
			continue
		}
		if t := strings.Join(strings.Fields(p.Text), " "); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func truncateTitle(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	cut := []rune(string(r[:max]))
	for i := len(cut) - 1; i > max/2; i-- {
		if cut[i] == ' ' {
			return strings.TrimSpace(string(cut[:i])) + "…"
		}
	}
	return strings.TrimSpace(string(cut)) + "…"
}

// deriveThreadTitle gera um título curto a partir do conteúdo da conversa
// (pergunta + resposta), em vez de apenas repetir a primeira pergunta.
func deriveThreadTitle(msgs []ChatMessageInput) string {
	var userTexts, assistantTexts []string
	for _, m := range msgs {
		texts := messageTexts(m)
		switch m.Role {
		case "user":
			userTexts = append(userTexts, texts...)
		case "assistant":
			assistantTexts = append(assistantTexts, texts...)
		}
	}
	all := append(append([]string{}, userTexts...), assistantTexts...)
	normalized := finance.NormalizeWords(strings.Join(all, " "))
	topics := []struct {
		title    string
		keywords []string
	}{
		{"Saúde financeira", []string{"saude financeira", "score"}},
		{"Dívidas e quitação", []string{"divida", "quitar", "quitacao", "parcela"}},
		{"Fluxo de caixa do mês", []string{"sobra", "fim do mes", "fluxo de caixa", "orcamento"}},
		{"Cartões e faturas", []string{"cartao", "fatura", "limite"}},
		{"Gastos por categoria", []string{"gasto", "categoria", "gastos"}},
		{"Metas financeiras", []string{"meta", "objetivo", "reserva"}},
		{"Saldos das contas", []string{"saldo", "conta", "contas"}},
	}
	for _, topic := range topics {
		for _, kw := range topic.keywords {
			if strings.Contains(normalized, kw) {
				return topic.title
			}
		}
	}
	if len(assistantTexts) > 0 {
		if s := strings.TrimSpace(assistantTexts[0]); s != "" {
			return truncateTitle(s, 60)
		}
	}
	if len(userTexts) > 0 {
		return truncateTitle(userTexts[0], 60)
	}
	return ""
}
