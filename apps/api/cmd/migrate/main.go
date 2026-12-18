package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"agentfic/api/internal/store"
)

func main() {
	direction := "up"
	if len(os.Args) > 1 {
		direction = os.Args[1]
	}
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL é obrigatória")
		os.Exit(1)
	}
	if err := store.Migrate(context.Background(), dbURL, direction); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
