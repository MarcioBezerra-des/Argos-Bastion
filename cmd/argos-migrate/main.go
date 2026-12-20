// Command argos-migrate applies the embedded schema migrations.
// It connects as the schema owner (argos_owner) from ARGOS_DB_OWNER_URL.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/MarcioBezerra-des/Argos-Bastion/internal/platform/db"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "argos-migrate:", err)
		os.Exit(1)
	}
}

func run() error {
	url := os.Getenv("ARGOS_DB_OWNER_URL")
	if url == "" {
		return errors.New("ARGOS_DB_OWNER_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	pool, err := db.Open(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()

	applied, err := db.Migrate(ctx, pool)
	for _, name := range applied {
		fmt.Println("applied", name)
	}
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		fmt.Println("schema up to date")
	}
	return nil
}
