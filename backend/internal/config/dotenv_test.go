package config

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"testing"
)

// Toutes les valeurs sont factices ; aucun test ne lit le vrai backend/.env.

func writeEnvFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// unsetForTest supprime la variable pendant le test et la restaure ensuite.
func unsetForTest(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "") // enregistre la restauration
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDotEnv_Parsing(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    map[string]string
	}{
		{"simple", "TEST_DOTENV_A=valeur\n", map[string]string{"TEST_DOTENV_A": "valeur"}},
		{"guillemets doubles", `TEST_DOTENV_A="sk-test-NE-PAS-FUITER"` + "\n", map[string]string{"TEST_DOTENV_A": "sk-test-NE-PAS-FUITER"}},
		{"guillemets simples", "TEST_DOTENV_A='avec espaces dedans'\n", map[string]string{"TEST_DOTENV_A": "avec espaces dedans"}},
		{"espaces autour", "  TEST_DOTENV_A  =   valeur   \n", map[string]string{"TEST_DOTENV_A": "valeur"}},
		{"espaces autour des guillemets", `TEST_DOTENV_A =  " a b "  ` + "\n", map[string]string{"TEST_DOTENV_A": " a b "}},
		{"signe égal dans la valeur", "TEST_DOTENV_A=postgres://u:p@h/db?x=1\n", map[string]string{"TEST_DOTENV_A": "postgres://u:p@h/db?x=1"}},
		{"valeur vide", "TEST_DOTENV_A=\n", map[string]string{"TEST_DOTENV_A": ""}},
		{
			"lignes vides et commentaires ignorés",
			"# commentaire\n\n   \nTEST_DOTENV_A=1\n  # autre commentaire\nTEST_DOTENV_B=2\n",
			map[string]string{"TEST_DOTENV_A": "1", "TEST_DOTENV_B": "2"},
		},
		{"fins de ligne Windows", "TEST_DOTENV_A=1\r\nTEST_DOTENV_B=2\r\n", map[string]string{"TEST_DOTENV_A": "1", "TEST_DOTENV_B": "2"}},
		{"sans saut de ligne final", "TEST_DOTENV_A=fin", map[string]string{"TEST_DOTENV_A": "fin"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unsetForTest(t, "TEST_DOTENV_A")
			unsetForTest(t, "TEST_DOTENV_B")
			if err := LoadDotEnv(writeEnvFile(t, tt.content)); err != nil {
				t.Fatalf("LoadDotEnv : %v", err)
			}
			for k, want := range tt.want {
				got, ok := os.LookupEnv(k)
				if !ok {
					t.Errorf("%s non définie", k)
				} else if got != want {
					t.Errorf("%s = %q, attendu %q", k, got, want)
				}
			}
		})
	}
}

func TestLoadDotEnv_NEcrasePasUneVariableDejaDefinie(t *testing.T) {
	t.Setenv("TEST_DOTENV_A", "depuis-l-environnement")
	t.Setenv("TEST_DOTENV_EMPTY", "") // définie mais vide : reste vide
	unsetForTest(t, "TEST_DOTENV_B")

	path := writeEnvFile(t, "TEST_DOTENV_A=depuis-le-fichier\nTEST_DOTENV_EMPTY=rempli\nTEST_DOTENV_B=nouvelle\n")
	if err := LoadDotEnv(path); err != nil {
		t.Fatalf("LoadDotEnv : %v", err)
	}
	if got := os.Getenv("TEST_DOTENV_A"); got != "depuis-l-environnement" {
		t.Errorf("TEST_DOTENV_A = %q, la variable existante ne doit pas être écrasée", got)
	}
	if got, _ := os.LookupEnv("TEST_DOTENV_EMPTY"); got != "" {
		t.Errorf("TEST_DOTENV_EMPTY = %q, une variable définie (même vide) ne doit pas être écrasée", got)
	}
	if got := os.Getenv("TEST_DOTENV_B"); got != "nouvelle" {
		t.Errorf("TEST_DOTENV_B = %q, attendu %q", got, "nouvelle")
	}
}

func TestLoadDotEnv_FichierAbsent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inexistant.env")
	if err := LoadDotEnv(path); err != nil {
		t.Errorf("fichier absent : err = %v, attendu nil", err)
	}
}

func TestLoadDotEnv_NEcritRienDansLesLogs(t *testing.T) {
	var logs bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(prev) })
	unsetForTest(t, "TEST_DOTENV_SECRET")

	path := writeEnvFile(t, "# clé factice\nTEST_DOTENV_SECRET=sk-test-NE-PAS-FUITER\n")
	if err := LoadDotEnv(path); err != nil {
		t.Fatalf("LoadDotEnv : %v", err)
	}
	if logs.Len() != 0 {
		t.Errorf("LoadDotEnv ne doit rien écrire dans les logs ; reçu %q", logs.String())
	}
	if got := os.Getenv("TEST_DOTENV_SECRET"); got != "sk-test-NE-PAS-FUITER" {
		t.Errorf("TEST_DOTENV_SECRET = %q", got)
	}
}
