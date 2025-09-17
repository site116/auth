package database

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"sort"

	"auth/migrations"
)

// RunMigrations executes the embedded SQL migrations using the psql command-line tool.
func RunMigrations(ctx context.Context, databaseURL string) error {
	if _, err := exec.LookPath("psql"); err != nil {
		return fmt.Errorf("psql binary not found: %w", err)
	}

	entries, err := migrations.Files.ReadDir(".")
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		contents, err := migrations.Files.ReadFile(entry.Name())
		if err != nil {
			return fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}

		if err := runSQL(ctx, databaseURL, contents); err != nil {
			return fmt.Errorf("run migration %s: %w", entry.Name(), err)
		}
	}

	return nil
}

func runSQL(ctx context.Context, databaseURL string, script []byte) error {
	cmd := exec.CommandContext(ctx, "psql", databaseURL, "-v", "ON_ERROR_STOP=1", "-q", "-X", "-f", "-")
	cmd.Stdin = bytes.NewReader(script)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if stderr.Len() > 0 {
			return fmt.Errorf("%v: %s", err, stderr.String())
		}
		return err
	}

	return nil
}
