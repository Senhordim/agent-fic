package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"agentfic/api/internal/auth"
	"agentfic/api/internal/store"
)

// Hash fictício usado para igualar o custo de verificação quando o e-mail não existe.
var dummyPasswordHash = sync.OnceValue(func() string {
	h, _ := auth.HashPassword("senha-ficticia-para-timing", auth.DefaultPasswordParams)
	return h
})

type userDTO struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

func toUserDTO(u store.User) userDTO {
	return userDTO{
		ID: u.ID.String(), Email: u.Email, Name: u.Name,
		CreatedAt: u.CreatedAt.UTC().Format(time.RFC3339),
	}
}

type registerRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func validateName(name string) (string, bool) {
	n := strings.TrimSpace(name)
	if c := utf8.RuneCountInString(n); c < 1 || c > 80 {
		return "", false
	}
	return n, true
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, userID uuid.UUID) error {
	raw, hash, err := auth.NewSessionToken()
	if err != nil {
		return err
	}
	expiresAt := s.now().Add(s.cfg.SessionTTL)
	if err := store.CreateSession(r.Context(), s.pool, userID, hash, expiresAt); err != nil {
		return err
	}
	s.setSessionCookie(w, raw, expiresAt)
	return nil
}

func (s *Server) writeHashError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errHashGateBusy) {
		writeError(w, http.StatusServiceUnavailable, codeUnavailable, "sistema ocupado; tente novamente em instantes")
		return
	}
	s.internalError(w, r, err)
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	email := auth.NormalizeEmail(req.Email)
	if !auth.ValidateEmail(email) {
		writeError(w, http.StatusBadRequest, codeValidation, "e-mail inválido")
		return
	}
	name, ok := validateName(req.Name)
	if !ok {
		writeError(w, http.StatusBadRequest, codeValidation, "nome inválido")
		return
	}
	if err := auth.ValidatePassword(req.Password); err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, "a senha deve ter entre 8 e 128 caracteres")
		return
	}
	var hash string
	err := s.hashGate.run(r.Context(), func() error {
		h, err := s.hashPassword(req.Password, auth.DefaultPasswordParams)
		if err != nil {
			return err
		}
		hash = h
		return nil
	})
	if err != nil {
		s.writeHashError(w, r, err)
		return
	}
	user, err := store.CreateUser(r.Context(), s.pool, email, name, hash)
	if err != nil {
		if errors.Is(err, store.ErrEmailTaken) {
			writeError(w, http.StatusConflict, codeEmailTaken, "e-mail já cadastrado")
			return
		}
		s.internalError(w, r, err)
		return
	}
	if err := s.startSession(w, r, user.ID); err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": toUserDTO(user)})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	email := auth.NormalizeEmail(req.Email)
	if email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, codeValidation, "e-mail e senha são obrigatórios")
		return
	}
	if !s.limiter.allow(email) {
		writeError(w, http.StatusTooManyRequests, codeRateLimited, "muitas tentativas; tente novamente em alguns minutos")
		return
	}
	user, err := store.GetUserByEmail(r.Context(), s.pool, email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			gateErr := s.hashGate.run(r.Context(), func() error {
				_, _ = s.verifyPassword(req.Password, dummyPasswordHash())
				return nil
			})
			if gateErr != nil {
				s.writeHashError(w, r, gateErr)
				return
			}
			s.limiter.recordFailure(email)
			writeError(w, http.StatusUnauthorized, codeInvalidCredentials, "e-mail ou senha inválidos")
			return
		}
		s.internalError(w, r, err)
		return
	}
	var ok bool
	err = s.hashGate.run(r.Context(), func() error {
		var verifyErr error
		ok, verifyErr = s.verifyPassword(req.Password, user.PasswordHash)
		return verifyErr
	})
	if errors.Is(err, errHashGateBusy) {
		s.writeHashError(w, r, err)
		return
	}
	if err != nil || !ok {
		s.limiter.recordFailure(email)
		writeError(w, http.StatusUnauthorized, codeInvalidCredentials, "e-mail ou senha inválidos")
		return
	}
	s.limiter.reset(email)
	if err := s.startSession(w, r, user.ID); err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": toUserDTO(user)})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if token, _, ok := s.extractToken(r); ok {
		if err := store.DeleteSessionByTokenHash(r.Context(), s.pool, auth.HashToken(token)); err != nil {
			s.internalError(w, r, err)
			return
		}
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request, ac authCtx) {
	user, err := store.GetUserByID(r.Context(), s.pool, ac.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, codeUnauthenticated, "sessão inválida ou expirada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	var household any
	if ac.HouseholdID != nil {
		name, err := store.GetHouseholdName(r.Context(), s.pool, *ac.HouseholdID)
		if err != nil {
			if !errors.Is(err, store.ErrNotFound) {
				s.internalError(w, r, err)
				return
			}
		} else {
			household = map[string]string{
				"id":   ac.HouseholdID.String(),
				"name": name,
				"role": ac.Role,
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user":      toUserDTO(user),
		"household": household,
	})
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request, ac authCtx) {
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := auth.ValidatePassword(req.NewPassword); err != nil {
		writeError(w, http.StatusBadRequest, codeValidation, "a nova senha deve ter entre 8 e 128 caracteres")
		return
	}
	user, err := store.GetUserByID(r.Context(), s.pool, ac.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, codeUnauthenticated, "sessão inválida ou expirada")
			return
		}
		s.internalError(w, r, err)
		return
	}
	var ok bool
	err = s.hashGate.run(r.Context(), func() error {
		var verifyErr error
		ok, verifyErr = s.verifyPassword(req.CurrentPassword, user.PasswordHash)
		return verifyErr
	})
	if errors.Is(err, errHashGateBusy) {
		s.writeHashError(w, r, err)
		return
	}
	if err != nil || !ok {
		writeError(w, http.StatusUnauthorized, codeInvalidCredentials, "senha atual inválida")
		return
	}
	var newHash string
	err = s.hashGate.run(r.Context(), func() error {
		h, hashErr := s.hashPassword(req.NewPassword, auth.DefaultPasswordParams)
		if hashErr != nil {
			return hashErr
		}
		newHash = h
		return nil
	})
	if err != nil {
		s.writeHashError(w, r, err)
		return
	}
	if err := store.UpdatePasswordAndRevokeSessions(r.Context(), s.pool, ac.UserID, newHash); err != nil {
		s.internalError(w, r, err)
		return
	}
	if err := s.startSession(w, r, ac.UserID); err != nil {
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
