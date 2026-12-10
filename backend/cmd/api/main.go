// Commande api : serveur HTTP de gestion de stock du dépôt.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarouaniHani/stock-management/backend/internal/assistant"
	"github.com/MarouaniHani/stock-management/backend/internal/config"
	"github.com/MarouaniHani/stock-management/backend/internal/db"
	"github.com/MarouaniHani/stock-management/backend/internal/movement"
	"github.com/MarouaniHani/stock-management/backend/internal/product"
)

const (
	defaultDatabaseURL = "postgres://app:app@localhost:5432/app?sslmode=disable"
	defaultPort        = "8080"
	allowedOrigin      = "http://localhost:8081" // web Expo (Metro)
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Variables locales (backend/.env, facultatif) ; l'environnement réel prime.
	if err := config.LoadDotEnv(".env"); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := openDB(ctx, getenv("DATABASE_URL", defaultDatabaseURL))
	if err != nil {
		return err
	}
	defer pool.Close()

	mux := http.NewServeMux()
	productSvc := product.NewService(product.NewPostgresRepository(pool))
	movementSvc := movement.NewService(movement.NewPostgresRepository(pool), time.Now)
	product.NewHandler(productSvc).RegisterRoutes(mux)
	movement.NewHandler(movementSvc).RegisterRoutes(mux)
	assistant.NewHandler(assistant.NewService(newChatModel(), movementSvc, productSvc)).RegisterRoutes(mux)

	srv := &http.Server{
		Addr:              ":" + getenv("PORT", defaultPort),
		Handler:           cors(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("API à l'écoute sur %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Println("arrêt en cours...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// newChatModel renvoie le modèle de l'assistant, ou nil (assistant désactivé,
// réponses 503) si ANTHROPIC_API_KEY est absente. La clé n'est jamais loguée.
func newChatModel() assistant.ChatModel {
	key := os.Getenv("ANTHROPIC_API_KEY")
	if key == "" {
		log.Println("assistant désactivé : ANTHROPIC_API_KEY absente")
		return nil
	}
	log.Println("assistant activé")
	return assistant.NewAnthropicModel(key)
}

// openDB ouvre le pool, vérifie la connexion et applique les migrations.
func openDB(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}
	if err := db.Migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// cors autorise le front web Expo (les applis natives n'envoient pas d'Origin) et répond aux requêtes de pré-vérification.
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") == allowedOrigin {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", allowedOrigin)
			h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type")
			h.Add("Vary", "Origin")
		}
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
