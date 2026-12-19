package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"agentfic/api/internal/auth"
	"agentfic/api/internal/store"
)

type authCtx struct {
	SessionID   uuid.UUID
	UserID      uuid.UUID
	HouseholdID *uuid.UUID
	Role        string
	TokenHash   []byte
	ExpiresAt   time.Time
}

const sessionRenewThreshold = 15 * 24 * time.Hour

// extractToken obtém o token de sessão do cookie ou de Authorization: Bearer <token>.
// ok=false indica token ausente ou header malformado.
func (s *Server) extractToken(r *http.Request) (token string, fromCookie bool, ok bool) {
	if c, err := r.Cookie(s.cfg.CookieName); err == nil && c.Value != "" {
		return c.Value, true, true
	}
	if ah := r.Header.Get("Authorization"); ah != "" {
		const prefix = "Bearer "
		if len(ah) > len(prefix) && strings.EqualFold(ah[:len(prefix)], prefix) {
			if t := strings.TrimSpace(ah[len(prefix):]); t != "" {
				return t, false, true
			}
		}
		return "", false, false
	}
	return "", false, false
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.cfg.CookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.cfg.CookieSecure,
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.cfg.CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.cfg.CookieSecure,
	})
}

func (s *Server) requireHousehold(next func(http.ResponseWriter, *http.Request, authCtx)) func(http.ResponseWriter, *http.Request, authCtx) {
	return func(w http.ResponseWriter, r *http.Request, ac authCtx) {
		if ac.HouseholdID == nil {
			writeError(w, http.StatusForbidden, codeForbidden, "você ainda não pertence a uma casa")
			return
		}
		next(w, r, ac)
	}
}

func (s *Server) requireAuth(next func(http.ResponseWriter, *http.Request, authCtx)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, fromCookie, ok := s.extractToken(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, codeUnauthenticated, "sessão inválida ou expirada")
			return
		}
		now := s.now()
		hash := auth.HashToken(token)
		info, err := store.GetSessionByTokenHash(r.Context(), s.pool, hash, now)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				if fromCookie {
					s.clearSessionCookie(w)
				}
				writeError(w, http.StatusUnauthorized, codeUnauthenticated, "sessão inválida ou expirada")
				return
			}
			s.internalError(w, r, err)
			return
		}

		expiresAt := info.ExpiresAt
		if info.ExpiresAt.Sub(now) < sessionRenewThreshold {
			expiresAt = now.Add(s.cfg.SessionTTL)
			if err := store.ExtendSession(r.Context(), s.pool, info.SessionID, expiresAt); err != nil {
				s.internalError(w, r, err)
				return
			}
			s.setSessionCookie(w, token, expiresAt)
		}

		ac := authCtx{
			SessionID:   info.SessionID,
			UserID:      info.UserID,
			HouseholdID: info.HouseholdID,
			Role:        info.Role,
			TokenHash:   hash,
			ExpiresAt:   expiresAt,
		}
		next(w, r, ac)
	}
}
