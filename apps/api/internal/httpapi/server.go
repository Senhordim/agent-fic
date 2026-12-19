package httpapi

import (
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/auth"
	"agentfic/api/internal/config"
)

type Server struct {
	cfg            config.Config
	pool           *pgxpool.Pool
	now            func() time.Time
	limiter        *loginLimiter
	hashGate       *hashGate
	authIPLimiter  *ipRateLimiter
	hashPassword   func(string, auth.PasswordParams) (string, error)
	verifyPassword func(string, string) (bool, error)
}

func envInt(key string, def int) int {
	if raw := os.Getenv(key); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			return n
		}
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if raw := os.Getenv(key); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil && d > 0 {
			return d
		}
	}
	return def
}

func NewServer(cfg config.Config, pool *pgxpool.Pool) *Server {
	s := &Server{
		cfg:  cfg,
		pool: pool,
		now:  time.Now,
	}
	s.limiter = newLoginLimiter(func() time.Time { return s.now() })
	s.hashGate = newHashGate(envInt("PASSWORD_HASH_CONCURRENCY", 2), envDuration("PASSWORD_HASH_WAIT_TIMEOUT", 2*time.Second))
	s.authIPLimiter = newIPRateLimiter(envInt("AUTH_IP_RATE_LIMIT", 120), time.Minute, func() time.Time { return s.now() })
	s.hashPassword = auth.HashPassword
	s.verifyPassword = auth.VerifyPassword
	return s
}

func (s *Server) withAuthIPLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.authIPLimiter != nil && !s.authIPLimiter.allow(clientIP(r)) {
			writeError(w, http.StatusTooManyRequests, codeRateLimited, "muitas requisições; tente novamente em instantes")
			return
		}
		next(w, r)
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /readyz", s.handleReadyz)
	mux.HandleFunc("POST /v1/auth/register", s.withAuthIPLimit(s.handleRegister))
	mux.HandleFunc("POST /v1/auth/login", s.withAuthIPLimit(s.handleLogin))
	mux.HandleFunc("POST /v1/auth/logout", s.withAuthIPLimit(s.handleLogout))
	mux.HandleFunc("GET /v1/me", s.requireAuth(s.handleMe))
	mux.HandleFunc("DELETE /v1/me", s.requireAuth(s.handleDeleteMe))
	mux.HandleFunc("POST /v1/me/password", s.requireAuth(s.handleChangePassword))
	mux.HandleFunc("POST /v1/households", s.requireAuth(s.handleCreateHousehold))
	mux.HandleFunc("GET /v1/households/current", s.requireAuth(s.handleCurrentHousehold))
	mux.HandleFunc("POST /v1/households/invites", s.requireAuth(s.handleCreateInvite))
	mux.HandleFunc("POST /v1/invites/accept", s.requireAuth(s.handleAcceptInvite))
	mux.HandleFunc("DELETE /v1/households/members/{userId}", s.requireAuth(s.handleRemoveMember))
	mux.HandleFunc("DELETE /v1/households", s.requireAuth(s.handleDeleteHousehold))
	mux.HandleFunc("GET /v1/households/export", s.requireAuth(s.requireHousehold(s.handleExportHousehold)))
	mux.HandleFunc("POST /v1/households/reset", s.requireAuth(s.handleResetHousehold))
	mux.HandleFunc("GET /v1/categories", s.requireAuth(s.requireHousehold(s.handleListCategories)))
	mux.HandleFunc("POST /v1/categories", s.requireAuth(s.requireHousehold(s.handleCreateCategory)))
	mux.HandleFunc("PATCH /v1/categories/{id}", s.requireAuth(s.requireHousehold(s.handleUpdateCategory)))
	mux.HandleFunc("DELETE /v1/categories/{id}", s.requireAuth(s.requireHousehold(s.handleDeleteCategory)))
	mux.HandleFunc("GET /v1/category-rules", s.requireAuth(s.requireHousehold(s.handleListCategoryRules)))
	mux.HandleFunc("POST /v1/category-rules", s.requireAuth(s.requireHousehold(s.handleCreateCategoryRule)))
	mux.HandleFunc("DELETE /v1/category-rules/{id}", s.requireAuth(s.requireHousehold(s.handleDeleteCategoryRule)))
	mux.HandleFunc("GET /v1/bank-accounts", s.requireAuth(s.requireHousehold(s.handleListBankAccounts)))
	mux.HandleFunc("POST /v1/bank-accounts", s.requireAuth(s.requireHousehold(s.handleCreateBankAccount)))
	mux.HandleFunc("GET /v1/bank-accounts/{id}", s.requireAuth(s.requireHousehold(s.handleGetBankAccount)))
	mux.HandleFunc("PATCH /v1/bank-accounts/{id}", s.requireAuth(s.requireHousehold(s.handleUpdateBankAccount)))
	mux.HandleFunc("GET /v1/transactions", s.requireAuth(s.requireHousehold(s.handleListTransactions)))
	mux.HandleFunc("POST /v1/transactions", s.requireAuth(s.requireHousehold(s.idempotent(s.handleCreateTransaction))))
	mux.HandleFunc("GET /v1/transactions/{id}", s.requireAuth(s.requireHousehold(s.handleGetTransaction)))
	mux.HandleFunc("PATCH /v1/transactions/{id}", s.requireAuth(s.requireHousehold(s.handleUpdateTransaction)))
	mux.HandleFunc("DELETE /v1/transactions/{id}", s.requireAuth(s.requireHousehold(s.handleDeleteTransaction)))
	mux.HandleFunc("POST /v1/transfers", s.requireAuth(s.requireHousehold(s.idempotent(s.handleCreateTransfer))))
	mux.HandleFunc("GET /v1/credit-cards", s.requireAuth(s.requireHousehold(s.handleListCreditCards)))
	mux.HandleFunc("POST /v1/credit-cards", s.requireAuth(s.requireHousehold(s.handleCreateCreditCard)))
	mux.HandleFunc("GET /v1/credit-cards/{id}", s.requireAuth(s.requireHousehold(s.handleGetCreditCard)))
	mux.HandleFunc("PATCH /v1/credit-cards/{id}", s.requireAuth(s.requireHousehold(s.handleUpdateCreditCard)))
	mux.HandleFunc("GET /v1/credit-cards/{id}/invoices", s.requireAuth(s.requireHousehold(s.handleCardInvoices)))
	mux.HandleFunc("GET /v1/purchases", s.requireAuth(s.requireHousehold(s.handleListPurchases)))
	mux.HandleFunc("POST /v1/purchases", s.requireAuth(s.requireHousehold(s.idempotent(s.handleCreatePurchase))))
	mux.HandleFunc("GET /v1/purchases/{id}", s.requireAuth(s.requireHousehold(s.handleGetPurchase)))
	mux.HandleFunc("PATCH /v1/purchases/{id}", s.requireAuth(s.requireHousehold(s.handleUpdatePurchase)))
	mux.HandleFunc("DELETE /v1/purchases/{id}", s.requireAuth(s.requireHousehold(s.handleDeletePurchase)))
	mux.HandleFunc("POST /v1/credit-cards/{id}/payments", s.requireAuth(s.requireHousehold(s.idempotent(s.handlePayCardInvoice))))
	mux.HandleFunc("DELETE /v1/card-payments/{id}", s.requireAuth(s.requireHousehold(s.handleReverseCardPayment)))
	mux.HandleFunc("GET /v1/future-incomes", s.requireAuth(s.requireHousehold(s.handleListFutureIncomes)))
	mux.HandleFunc("POST /v1/future-incomes", s.requireAuth(s.requireHousehold(s.handleCreateFutureIncome)))
	mux.HandleFunc("PATCH /v1/future-incomes/{id}", s.requireAuth(s.requireHousehold(s.handleUpdateFutureIncome)))
	mux.HandleFunc("DELETE /v1/future-incomes/{id}", s.requireAuth(s.requireHousehold(s.handleDeleteFutureIncome)))
	mux.HandleFunc("POST /v1/future-incomes/{id}/receive", s.requireAuth(s.requireHousehold(s.idempotent(s.handleReceiveFutureIncome))))
	mux.HandleFunc("DELETE /v1/future-incomes/{id}/receive", s.requireAuth(s.requireHousehold(s.handleReverseFutureIncomeReceive)))
	mux.HandleFunc("POST /v1/future-incomes/{id}/cancel", s.requireAuth(s.requireHousehold(s.handleCancelFutureIncome)))
	mux.HandleFunc("GET /v1/debts", s.requireAuth(s.requireHousehold(s.handleListDebts)))
	mux.HandleFunc("POST /v1/debts", s.requireAuth(s.requireHousehold(s.handleCreateDebt)))
	mux.HandleFunc("GET /v1/debts/{id}", s.requireAuth(s.requireHousehold(s.handleGetDebt)))
	mux.HandleFunc("PATCH /v1/debts/{id}", s.requireAuth(s.requireHousehold(s.handleUpdateDebt)))
	mux.HandleFunc("DELETE /v1/debts/{id}", s.requireAuth(s.requireHousehold(s.handleDeleteDebt)))
	mux.HandleFunc("POST /v1/debts/{id}/payments", s.requireAuth(s.requireHousehold(s.idempotent(s.handlePayDebt))))
	mux.HandleFunc("DELETE /v1/debts/{id}/payments/{paymentId}", s.requireAuth(s.requireHousehold(s.handleReverseDebtPayment)))
	mux.HandleFunc("POST /v1/debts/{id}/balance-updates", s.requireAuth(s.requireHousehold(s.idempotent(s.handleUpdateDebtBalance))))
	mux.HandleFunc("GET /v1/movements", s.requireAuth(s.requireHousehold(s.handleListMovements)))
	mux.HandleFunc("GET /v1/dashboard", s.requireAuth(s.requireHousehold(s.handleGetDashboard)))
	mux.HandleFunc("GET /v1/health-score", s.requireAuth(s.requireHousehold(s.handleHealthScore)))
	mux.HandleFunc("GET /v1/cashflow", s.requireAuth(s.requireHousehold(s.handleCashflow)))
	mux.HandleFunc("POST /v1/debt-strategies/simulate", s.requireAuth(s.requireHousehold(s.handleSimulateDebts)))
	mux.HandleFunc("GET /v1/alerts", s.requireAuth(s.requireHousehold(s.handleListAlerts)))
	mux.HandleFunc("POST /v1/alerts/read-all", s.requireAuth(s.requireHousehold(s.handleReadAllAlerts)))
	mux.HandleFunc("POST /v1/alerts/{id}/read", s.requireAuth(s.requireHousehold(s.handleReadAlert)))
	mux.HandleFunc("GET /v1/chat/threads", s.requireAuth(s.requireHousehold(s.handleListChatThreads)))
	mux.HandleFunc("POST /v1/chat/threads", s.requireAuth(s.requireHousehold(s.handleCreateChatThread)))
	mux.HandleFunc("GET /v1/chat/threads/{id}", s.requireAuth(s.requireHousehold(s.handleGetChatThread)))
	mux.HandleFunc("PATCH /v1/chat/threads/{id}", s.requireAuth(s.requireHousehold(s.handleUpdateChatThread)))
	mux.HandleFunc("DELETE /v1/chat/threads/{id}", s.requireAuth(s.requireHousehold(s.handleDeleteChatThread)))
	mux.HandleFunc("PUT /v1/chat/threads/{id}/messages", s.requireAuth(s.requireHousehold(s.handlePutChatMessages)))
	mux.HandleFunc("POST /v1/llm-usage", s.requireAuth(s.requireHousehold(s.handleCreateLLMUsage)))
	mux.HandleFunc("POST /v1/llm-usage/reserve", s.requireAuth(s.requireHousehold(s.handleReserveLLMUsage)))
	mux.HandleFunc("PATCH /v1/llm-usage/{id}", s.requireAuth(s.requireHousehold(s.handleUpdateLLMUsage)))
	mux.HandleFunc("GET /v1/llm-usage/summary", s.requireAuth(s.requireHousehold(s.handleLLMUsageSummary)))
	mux.HandleFunc("GET /v1/chat/rate-limit", s.requireAuth(s.requireHousehold(s.handleChatRateLimit)))
	mux.HandleFunc("GET /v1/spending-by-category", s.requireAuth(s.requireHousehold(s.handleSpendingByCategory)))
	mux.HandleFunc("POST /v1/ofx/preview", s.requireAuth(s.requireHousehold(s.handleOFXPreview)))
	mux.HandleFunc("POST /v1/ofx/import", s.requireAuth(s.requireHousehold(s.handleOFXImport)))
	mux.HandleFunc("GET /v1/ofx/last-import", s.requireAuth(s.requireHousehold(s.handleOFXLastImport)))
	return mux
}
