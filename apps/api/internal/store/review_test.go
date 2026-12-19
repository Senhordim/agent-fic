package store_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
	"agentfic/api/internal/testutil"
)

func storeSeed(t *testing.T) (*pgxpool.Pool, uuid.UUID, uuid.UUID) {
	t.Helper()
	pool := testutil.NewTestPool(t)
	ctx := context.Background()
	user, err := store.CreateUser(ctx, pool, "ana@example.com", "Ana", "hash")
	if err != nil {
		t.Fatalf("store.CreateUser: %v", err)
	}
	hh, err := store.CreateHouseholdWithOwner(ctx, pool, user.ID, "Casa")
	if err != nil {
		t.Fatalf("CreateHousehold: %v", err)
	}
	return pool, hh.ID, user.ID
}

func storeCategory(t *testing.T, pool *pgxpool.Pool, hh uuid.UUID, name, kind string) store.Category {
	t.Helper()
	cats, err := store.ListCategories(context.Background(), pool, hh, kind, false)
	if err != nil {
		t.Fatalf("store.ListCategories: %v", err)
	}
	for _, c := range cats {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("categoria %s/%s não encontrada", name, kind)
	return store.Category{}
}

func TestReceiveMonthlyFutureIncomeEarlyAdvancesFromExpectedOn(t *testing.T) {
	pool, hh, user := storeSeed(t)
	ctx := context.Background()
	acc, err := store.CreateBankAccount(ctx, pool, hh, store.AccountInput{Name: "Conta", Type: "checking"})
	if err != nil {
		t.Fatalf("account: %v", err)
	}
	salario := storeCategory(t, pool, hh, "Salário", "income")
	expected, _ := finance.ParseDate("2027-01-05")
	item, err := store.CreateFutureIncome(ctx, pool, hh, user, store.FutureIncomeInput{
		Description: "Salário", AmountCents: 100000, ExpectedOn: expected, CategoryID: salario.ID, Recurrence: "monthly",
	})
	if err != nil {
		t.Fatalf("store.CreateFutureIncome: %v", err)
	}
	occurred, _ := finance.ParseDate("2027-01-03")
	updated, _, err := store.ReceiveFutureIncome(ctx, pool, hh, user, item.ID, acc.ID, occurred, nil)
	if err != nil {
		t.Fatalf("store.ReceiveFutureIncome: %v", err)
	}
	if got := finance.FormatDate(updated.ExpectedOn); got != "2027-02-05" {
		t.Errorf("expected_on = %s, want 2027-02-05", got)
	}
}

func TestUpdateCardClosingDayRefusedWhenCardHasPayments(t *testing.T) {
	pool, hh, user := storeSeed(t)
	ctx := context.Background()
	acc, err := store.CreateBankAccount(ctx, pool, hh, store.AccountInput{Name: "Conta", Type: "checking", InitialBalanceCents: 100000})
	if err != nil {
		t.Fatalf("account: %v", err)
	}
	mercado := storeCategory(t, pool, hh, "Mercado", "expense")
	card, err := store.CreateCreditCard(ctx, pool, hh, store.CardInput{Name: "Cartão", LimitCents: 500000, ClosingDay: 10, DueDay: 20})
	if err != nil {
		t.Fatalf("card: %v", err)
	}
	purchaseDate, _ := finance.ParseDate("2026-12-08")
	if _, err := store.CreatePurchase(ctx, pool, hh, user, store.PurchaseInput{
		CreditCardID: card.ID, Description: "Compra", CategoryID: mercado.ID,
		TotalAmountCents: 10000, InstallmentsCount: 1, PurchaseDate: purchaseDate,
	}); err != nil {
		t.Fatalf("purchase: %v", err)
	}
	closing, _ := finance.ParseDate("2026-12-10")
	paidOn, _ := finance.ParseDate("2026-12-12")
	if _, _, err := store.PayCardInvoice(ctx, pool, hh, user, card.ID, closing, acc.ID, nil, paidOn); err != nil {
		t.Fatalf("store.PayCardInvoice: %v", err)
	}
	newClosing := 15
	_, err = store.UpdateCreditCard(ctx, pool, hh, card.ID, store.CardUpdate{ClosingDay: &newClosing})
	if !errors.Is(err, store.ErrCardHasPayments) {
		t.Fatalf("store.UpdateCreditCard closing_day = %v, want store.ErrCardHasPayments", err)
	}
}

func TestPaidPurchaseCannotBeUpdatedOrDeleted(t *testing.T) {
	pool, hh, user := storeSeed(t)
	ctx := context.Background()
	acc, err := store.CreateBankAccount(ctx, pool, hh, store.AccountInput{Name: "Conta", Type: "checking", InitialBalanceCents: 100000})
	if err != nil {
		t.Fatalf("account: %v", err)
	}
	mercado := storeCategory(t, pool, hh, "Mercado", "expense")
	card, err := store.CreateCreditCard(ctx, pool, hh, store.CardInput{Name: "Cartão", LimitCents: 500000, ClosingDay: 10, DueDay: 20})
	if err != nil {
		t.Fatalf("card: %v", err)
	}
	dateA, _ := finance.ParseDate("2026-12-08")
	purchaseA, err := store.CreatePurchase(ctx, pool, hh, user, store.PurchaseInput{
		CreditCardID: card.ID, Description: "Compra A", CategoryID: mercado.ID,
		TotalAmountCents: 10000, InstallmentsCount: 1, PurchaseDate: dateA,
	})
	if err != nil {
		t.Fatalf("purchase A: %v", err)
	}
	dateB, _ := finance.ParseDate("2026-12-12")
	if _, err := store.CreatePurchase(ctx, pool, hh, user, store.PurchaseInput{
		CreditCardID: card.ID, Description: "Compra B", CategoryID: mercado.ID,
		TotalAmountCents: 20000, InstallmentsCount: 1, PurchaseDate: dateB,
	}); err != nil {
		t.Fatalf("purchase B: %v", err)
	}
	closing, _ := finance.ParseDate("2026-12-10")
	paidOn, _ := finance.ParseDate("2026-12-15")
	if _, _, err := store.PayCardInvoice(ctx, pool, hh, user, card.ID, closing, acc.ID, nil, paidOn); err != nil {
		t.Fatalf("store.PayCardInvoice: %v", err)
	}
	if err := store.DeletePurchase(ctx, pool, hh, purchaseA.ID); !errors.Is(err, store.ErrPurchasePaid) {
		t.Errorf("store.DeletePurchase A = %v, want store.ErrPurchasePaid", err)
	}
	desc := "changed"
	if _, err := store.UpdatePurchase(ctx, pool, hh, purchaseA.ID, store.PurchaseUpdate{Description: &desc}); !errors.Is(err, store.ErrPurchasePaid) {
		t.Errorf("store.UpdatePurchase A = %v, want store.ErrPurchasePaid", err)
	}
	cardAfter, err := store.GetCreditCard(ctx, pool, hh, card.ID)
	if err != nil {
		t.Fatalf("store.GetCreditCard: %v", err)
	}
	if cardAfter.UsedCents != 20000 {
		t.Errorf("used_cents = %d, want 20000", cardAfter.UsedCents)
	}
}

func chatMsgInput(id, role, text string) store.ChatMessageInput {
	parts, _ := json.Marshal([]map[string]string{{"type": "text", "text": text}})
	return store.ChatMessageInput{MessageID: id, Role: role, Parts: parts}
}

func TestPutChatMessagesPreservesOrderAcrossRounds(t *testing.T) {
	pool, hh, user := storeSeed(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC)
	thread, err := store.CreateChatThread(ctx, pool, hh, user, "", now)
	if err != nil {
		t.Fatalf("store.CreateChatThread: %v", err)
	}
	first := make([]store.ChatMessageInput, 0, 30)
	for i := 0; i < 30; i++ {
		first = append(first, chatMsgInput("m"+string(rune('A'+i)), "user", "msg"))
	}
	if _, err := store.PutChatMessages(ctx, pool, hh, user, thread.ID, first, now); err != nil {
		t.Fatalf("store.PutChatMessages 1: %v", err)
	}
	second := make([]store.ChatMessageInput, 0, 25)
	for i := 25; i < 50; i++ {
		second = append(second, chatMsgInput("m"+string(rune('A'+i)), "user", "msg"))
	}
	if _, err := store.PutChatMessages(ctx, pool, hh, user, thread.ID, second, now); err != nil {
		t.Fatalf("store.PutChatMessages 2: %v", err)
	}
	msgs, err := store.ListChatMessages(ctx, pool, thread.ID)
	if err != nil {
		t.Fatalf("store.ListChatMessages: %v", err)
	}
	if len(msgs) != 50 {
		t.Fatalf("messages = %d, want 50", len(msgs))
	}
	for i, m := range msgs {
		want := "m" + string(rune('A'+i))
		if m.MessageID != want || m.Seq < i-1 {
			t.Errorf("posição %d = %q seq %d, want %q", i, m.MessageID, m.Seq, want)
		}
		wantSeq := i
		if m.Seq != wantSeq {
			t.Errorf("seq de %s = %d, want %d", m.MessageID, m.Seq, wantSeq)
		}
	}
}
