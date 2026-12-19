package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"net/http"
	"strings"

	"agentfic/api/internal/store"
)

type captureWriter struct {
	header http.Header
	status int
	buf    bytes.Buffer
}

func newCaptureWriter() *captureWriter {
	return &captureWriter{header: make(http.Header)}
}

func (c *captureWriter) Header() http.Header { return c.header }

func (c *captureWriter) WriteHeader(status int) {
	if c.status == 0 {
		c.status = status
	}
}

func (c *captureWriter) Write(b []byte) (int, error) {
	if c.status == 0 {
		c.status = http.StatusOK
	}
	return c.buf.Write(b)
}

// idempotent aplica o suporte a Idempotency-Key em handlers autenticados com household.
func (s *Server) idempotent(next func(http.ResponseWriter, *http.Request, authCtx)) func(http.ResponseWriter, *http.Request, authCtx) {
	return func(w http.ResponseWriter, r *http.Request, ac authCtx) {
		rawKey := r.Header.Get("Idempotency-Key")
		if rawKey == "" {
			next(w, r, ac)
			return
		}
		key := strings.TrimSpace(rawKey)
		if key == "" || len(key) > 255 {
			writeError(w, http.StatusBadRequest, codeValidation, "Idempotency-Key inválida (1 a 255 caracteres)")
			return
		}

		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		if err != nil {
			var mbe *http.MaxBytesError
			if errors.As(err, &mbe) {
				writeError(w, http.StatusRequestEntityTooLarge, codePayloadTooLarge, "corpo da requisição muito grande")
				return
			}
			writeError(w, http.StatusBadRequest, codeValidation, "corpo inválido")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		h := sha256.New()
		h.Write([]byte(r.Method + "\n" + r.URL.Path + "\n"))
		h.Write(body)
		sum := h.Sum(nil)

		state, won, err := store.ClaimIdempotencyKey(r.Context(), s.pool, *ac.HouseholdID, key, sum, s.now())
		if err != nil {
			if errors.Is(err, store.ErrConflict) {
				writeError(w, http.StatusConflict, codeConflict, "Idempotency-Key reutilizada com outra requisição ou ainda em andamento")
				return
			}
			s.internalError(w, r, err)
			return
		}
		if !won {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Idempotent-Replayed", "true")
			w.WriteHeader(state.StatusCode)
			if state.Body != "" {
				_, _ = io.WriteString(w, state.Body)
			}
			return
		}

		cap := newCaptureWriter()
		next(cap, r, ac)
		if cap.status == 0 {
			cap.status = http.StatusOK
		}
		finishCtx := context.WithoutCancel(r.Context())
		if cap.status >= 200 && cap.status < 300 {
			if err := store.CompleteIdempotencyKey(finishCtx, s.pool, *ac.HouseholdID, key, cap.status, cap.buf.String()); err != nil {
				s.internalError(w, r, err)
				return
			}
		} else {
			if err := store.ReleaseIdempotencyKey(finishCtx, s.pool, *ac.HouseholdID, key); err != nil {
				s.internalError(w, r, err)
				return
			}
		}
		for k, vals := range cap.header {
			for _, v := range vals {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(cap.status)
		_, _ = w.Write(cap.buf.Bytes())
	}
}
