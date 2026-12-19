package intel

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/finance"
	"agentfic/api/internal/store"
	"agentfic/api/internal/testutil"
)

func intelSeed(t *testing.T) (*pgxpool.Pool, uuid.UUID, uuid.UUID) {
	t.Helper()
	pool := testutil.NewTestPool(t)
	ctx := context.Background()
	user, err := store.CreateUser(ctx, pool, "ana@example.com", "Ana", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	hh, err := store.CreateHouseholdWithOwner(ctx, pool, user.ID, "Casa")
	if err != nil {
		t.Fatalf("CreateHousehold: %v", err)
	}
	return pool, hh.ID, user.ID
}

func intelCategoryID(t *testing.T, pool *pgxpool.Pool, hh uuid.UUID, name, kind string) uuid.UUID {
	t.Helper()
	cats, err := store.ListCategories(context.Background(), pool, hh, kind, false)
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}
	for _, c := range cats {
		if c.Name == name {
			return c.ID
		}
	}
	t.Fatalf("categoria %s/%s não encontrada", name, kind)
	return uuid.Nil
}

func addTx(t *testing.T, pool *pgxpool.Pool, hh, user uuid.UUID, kind string, cents int64, date, desc string, catID, accID uuid.UUID) {
	t.Helper()
	d, _ := finance.ParseDate(date)
	if _, err := store.CreateTransaction(context.Background(), pool, hh, user, store.TransactionInput{
		Kind: kind, AmountCents: cents, OccurredOn: d, Description: desc, CategoryID: catID, BankAccountID: accID,
	}); err != nil {
		t.Fatalf("CreateTransaction: %v", err)
	}
}

func TestScoreInputsAveragesOnlyMonthsWithData(t *testing.T) {
	pool, hh, user := intelSeed(t)
	ctx := context.Background()
	acc, err := store.CreateBankAccount(ctx, pool, hh, store.AccountInput{Name: "Conta", Type: "checking"})
	if err != nil {
		t.Fatalf("account: %v", err)
	}
	salario := intelCategoryID(t, pool, hh, "Salário", "income")
	mercado := intelCategoryID(t, pool, hh, "Mercado", "expense")
	today := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)

	// 1 mês com dados (nov): média = valor do mês, não /3.
	addTx(t, pool, hh, user, "income", 30000, "2026-11-05", "Salário nov", salario, acc.ID)
	addTx(t, pool, hh, user, "expense", 6000, "2026-11-10", "Mercado nov", mercado, acc.ID)
	in, err := ScoreInputsFor(ctx, pool, hh, today)
	if err != nil {
		t.Fatalf("ScoreInputsFor: %v", err)
	}
	if in.MonthlyIncomeCents != 30000 || in.MonthlyExpenseCents != 6000 {
		t.Errorf("1 mês = income %d expense %d, want 30000/6000", in.MonthlyIncomeCents, in.MonthlyExpenseCents)
	}

	// 2 meses com dados (out+nov): média simples dos 2 meses.
	addTx(t, pool, hh, user, "income", 60000, "2026-10-05", "Salário out", salario, acc.ID)
	addTx(t, pool, hh, user, "expense", 9000, "2026-10-10", "Mercado out", mercado, acc.ID)
	in, _ = ScoreInputsFor(ctx, pool, hh, today)
	if in.MonthlyIncomeCents != 45000 || in.MonthlyExpenseCents != 7500 {
		t.Errorf("2 meses = income %d expense %d, want 45000/7500", in.MonthlyIncomeCents, in.MonthlyExpenseCents)
	}

	// 3 meses com dados (set+out+nov): média dos 3.
	addTx(t, pool, hh, user, "income", 90000, "2026-09-05", "Salário set", salario, acc.ID)
	addTx(t, pool, hh, user, "expense", 12000, "2026-09-10", "Mercado set", mercado, acc.ID)
	in, _ = ScoreInputsFor(ctx, pool, hh, today)
	if in.MonthlyIncomeCents != 60000 || in.MonthlyExpenseCents != 9000 {
		t.Errorf("3 meses = income %d expense %d, want 60000/9000", in.MonthlyIncomeCents, in.MonthlyExpenseCents)
	}
}

func TestCashflowIncludesOverdueOpenInvoiceToday(t *testing.T) {
	pool, hh, user := intelSeed(t)
	ctx := context.Background()
	if _, err := store.CreateBankAccount(ctx, pool, hh, store.AccountInput{Name: "Conta", Type: "checking", InitialBalanceCents: 100000}); err != nil {
		t.Fatalf("account: %v", err)
	}
	card, err := store.CreateCreditCard(ctx, pool, hh, store.CardInput{Name: "Cartão", LimitCents: 1000000, ClosingDay: 5, DueDay: 10})
	if err != nil {
		t.Fatalf("card: %v", err)
	}
	mercado := intelCategoryID(t, pool, hh, "Mercado", "expense")
	purchaseDate, _ := finance.ParseDate("2026-11-06")
	if _, err := store.CreatePurchase(ctx, pool, hh, user, store.PurchaseInput{
		CreditCardID: card.ID, Description: "Compra", CategoryID: mercado,
		TotalAmountCents: 300000, InstallmentsCount: 1, PurchaseDate: purchaseDate,
	}); err != nil {
		t.Fatalf("purchase: %v", err)
	}
	today := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	cf, err := Cashflow(ctx, pool, hh, today, 30)
	if err != nil {
		t.Fatalf("Cashflow: %v", err)
	}
	if cf.FirstNegativeDate == nil || !cf.FirstNegativeDate.Equal(today) {
		t.Fatalf("first_negative_date = %v, want %v", cf.FirstNegativeDate, today)
	}
	if cf.LowestBalanceCents != -200000 {
		t.Errorf("lowest = %d, want -200000", cf.LowestBalanceCents)
	}
	found := false
	for _, e := range cf.Events {
		if e.Type == "card_invoice" && e.AmountCents == 300000 && e.Date.Equal(today) {
			found = true
		}
	}
	if !found {
		t.Errorf("evento de fatura vencida em hoje ausente: %+v", cf.Events)
	}
}

func TestPayDebtDecrementsRemainingAndSkipsPaidMonthInProjection(t *testing.T) {
	pool, hh, user := intelSeed(t)
	ctx := context.Background()
	acc, err := store.CreateBankAccount(ctx, pool, hh, store.AccountInput{Name: "Conta", Type: "checking", InitialBalanceCents: 100000})
	if err != nil {
		t.Fatalf("account: %v", err)
	}
	dueDay := 20
	installment := int64(10000)
	remaining := 10
	debt, err := store.CreateDebt(ctx, pool, hh, store.DebtInput{
		Name: "Dívida", Kind: "loan", OutstandingBalanceCents: 100000,
		InstallmentAmountCents: &installment, InstallmentsRemaining: &remaining, DueDay: &dueDay,
	})
	if err != nil {
		t.Fatalf("debt: %v", err)
	}
	dividas := intelCategoryID(t, pool, hh, "Dívidas", "expense")
	paidOn, _ := finance.ParseDate("2026-12-05")
	updated, _, err := store.PayDebt(ctx, pool, hh, user, debt.ID, acc.ID, dividas, 10000, paidOn, "")
	if err != nil {
		t.Fatalf("PayDebt: %v", err)
	}
	if updated.InstallmentsRemaining == nil || *updated.InstallmentsRemaining != 9 {
		t.Fatalf("installments_remaining = %v, want 9", updated.InstallmentsRemaining)
	}
	today := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	cf, err := Cashflow(ctx, pool, hh, today, 60)
	if err != nil {
		t.Fatalf("Cashflow: %v", err)
	}
	var dates []string
	for _, e := range cf.Events {
		if e.Type == "debt_installment" {
			dates = append(dates, finance.FormatDate(e.Date))
		}
	}
	if len(dates) != 1 || dates[0] != "2027-01-20" {
		t.Errorf("parcelas projetadas = %v, want [2027-01-20]", dates)
	}
}
