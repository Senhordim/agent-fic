package httpapi

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/config"
)

type Server struct {
	cfg     config.Config
	pool    *pgxpool.Pool
	now     func() time.Time
	limiter *loginLimiter
}

func NewServer(cfg config.Config, pool *pgxpool.Pool) *Server {
	s := &Server{
		cfg:  cfg,
		pool: pool,
		now:  time.Now,
	}
	s.limiter = newLoginLimiter(func() time.Time { return s.now() })
	return s
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /readyz", s.handleReadyz)
	mux.HandleFunc("POST /v1/auth/register", s.handleRegister)
	mux.HandleFunc("POST /v1/auth/login", s.handleLogin)
	mux.HandleFunc("POST /v1/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /v1/me", s.requireAuth(s.handleMe))
	return mux
}
