package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

type listResponse[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"next_cursor"`
}

func decodeList[T any](t *testing.T, rec *httptest.ResponseRecorder) ([]T, *string) {
	t.Helper()
	var out listResponse[T]
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode list: %v body=%s", err, rec.Body.String())
	}
	return out.Items, out.NextCursor
}
