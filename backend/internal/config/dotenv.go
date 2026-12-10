// Package config charge la configuration locale du serveur.
package config

import (
	"bufio"
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strings"
)

// LoadDotEnv lit un fichier .env (KEY=VALUE, une variable par ligne) et
// définit les variables qui ne sont pas déjà présentes dans l'environnement
// (une variable définie, même vide, n'est jamais écrasée).
//
// Règles : lignes vides et commentaires (#) ignorés, ainsi que les lignes sans
// « = » ; espaces autour de la clé et de la valeur retirés ; guillemets simples
// ou doubles entourant la valeur retirés (leur contenu est gardé tel quel).
// Un fichier absent n'est pas une erreur. Rien n'est écrit dans les logs, et
// les erreurs ne contiennent jamais de valeur lue.
func LoadDotEnv(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return errors.New("config : lecture du fichier .env impossible")
	}

	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		value = unquote(strings.TrimSpace(value))
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return errors.New("config : variable invalide dans le fichier .env")
		}
	}
	if sc.Err() != nil {
		return errors.New("config : fichier .env illisible")
	}
	return nil
}

// unquote retire une paire de guillemets (simples ou doubles) entourant v.
func unquote(v string) string {
	if len(v) >= 2 {
		if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
			return v[1 : len(v)-1]
		}
	}
	return v
}
