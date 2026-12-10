// Package dbtest fournit l'URL de la base PostgreSQL réservée aux tests
// d'intégration. Il ne sert qu'aux fichiers *_test.go.
//
// Les tests d'intégration vident les tables : ils ne doivent jamais toucher la
// base de l'application. Ils lisent donc TEST_DATABASE_URL (jamais DATABASE_URL)
// et refusent toute base dont le nom ne se termine pas par « _test ».
//
//	TEST_DATABASE_URL=postgres://app:app@localhost:5432/app_test?sslmode=disable
//
// La base app_test est créée par init-test-db.ps1 (appelé aussi par start-demo.ps1).
package dbtest

import (
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnvVar est la variable d'environnement qui désigne la base de test.
const EnvVar = "TEST_DATABASE_URL"

// requiredSuffix est le suffixe obligatoire du nom de la base de test.
const requiredSuffix = "_test"

// URL renvoie l'URL de la base de test. Si TEST_DATABASE_URL n'est pas défini,
// le test est ignoré ; si l'URL est invalide ou désigne une base dont le nom ne
// se termine pas par « _test », le test échoue sans rien toucher.
func URL(t testing.TB) string {
	t.Helper()
	url := os.Getenv(EnvVar)
	if url == "" {
		t.Skip(EnvVar + " non défini : tests d'intégration PostgreSQL ignorés")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatalf("%s invalide : %v", EnvVar, err)
	}
	if name := cfg.ConnConfig.Database; !strings.HasSuffix(name, requiredSuffix) {
		t.Fatalf("%s désigne la base %q : refusé, le nom d'une base de test doit se terminer par %q (ex. app_test)", EnvVar, name, requiredSuffix)
	}
	return url
}
