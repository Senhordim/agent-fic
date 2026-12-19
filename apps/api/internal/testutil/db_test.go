package testutil

import "testing"

func TestIsTestDatabaseURL(t *testing.T) {
	cases := map[string]bool{
		"postgres://financas:financas@localhost:55432/financas_test?sslmode=disable":     true,
		"postgres://financas:financas@localhost:55432/financas_test":                     true,
		"postgres://financas:financas@localhost:55432/financas?sslmode=disable":          false,
		"postgres://financas:financas@localhost:55432/financas_test_dev?sslmode=disable": false,
		"": false,
	}
	for raw, want := range cases {
		if got := isTestDatabaseURL(raw); got != want {
			t.Errorf("isTestDatabaseURL(%q) = %v, want %v", raw, got, want)
		}
	}
}
