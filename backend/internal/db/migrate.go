// Package db regroupe l'accès commun à PostgreSQL (migrations).
package db

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// migrationLockID identifie le verrou consultatif qui sérialise les migrations
// lorsque plusieurs processus démarrent en même temps.
const migrationLockID int64 = 727274001

// Migrate applique, dans l'ordre alphabétique, les fichiers SQL embarqués qui
// n'ont pas encore été appliqués. Chaque version appliquée est enregistrée dans
// schema_migrations : un second appel est sans effet (idempotent).
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		return fmt.Errorf("liste des migrations : %w", err)
	}
	sort.Strings(names)

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("début de transaction de migration : %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sans effet après Commit

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", migrationLockID); err != nil {
		return fmt.Errorf("verrou de migration : %w", err)
	}
	if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    text        PRIMARY KEY,
		applied_at timestamptz NOT NULL DEFAULT now()
	)`); err != nil {
		return fmt.Errorf("création de schema_migrations : %w", err)
	}

	for _, name := range names {
		version := name[len("migrations/"):]
		var applied bool
		if err := tx.QueryRow(ctx,
			"SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)", version,
		).Scan(&applied); err != nil {
			return fmt.Errorf("lecture de schema_migrations : %w", err)
		}
		if applied {
			continue
		}
		sql, err := migrationFiles.ReadFile(name)
		if err != nil {
			return fmt.Errorf("lecture de %s : %w", version, err)
		}
		// Sans argument, pgx utilise le protocole simple : plusieurs
		// instructions par fichier sont acceptées.
		if _, err := tx.Exec(ctx, string(sql), pgx.QueryExecModeSimpleProtocol); err != nil {
			return fmt.Errorf("migration %s : %w", version, err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
			return fmt.Errorf("enregistrement de %s : %w", version, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("validation des migrations : %w", err)
	}
	return nil
}
