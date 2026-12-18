package httpapi

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"agentfic/api/internal/config"
)

type Server struct {
	cfg  config.Config
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewServer(cfg config.Config, pool *pgxpool.Pool) *Server {
	return &Server{
		cfg:  cfg,
		pool: pool,
		now:  time.Now,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /readyz", s.handleReadyz)
	return mux
}
