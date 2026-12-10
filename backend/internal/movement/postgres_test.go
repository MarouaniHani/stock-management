package movement

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarouaniHani/stock-management/backend/internal/db"
	"github.com/MarouaniHani/stock-management/backend/internal/dbtest"
	"github.com/MarouaniHani/stock-management/backend/internal/product"
)

// Tests d'intégration du dépôt PostgreSQL des mouvements.
// Ils nécessitent la base de test : TEST_DATABASE_URL doit être défini, sinon ils
// sont ignorés (voir le paquet dbtest ; jamais DATABASE_URL ni la base app).
//
//	TEST_DATABASE_URL=postgres://app:app@localhost:5432/app_test?sslmode=disable
//
// Isolation : `go test ./...` lance les paquets en parallèle. Pour que les
// TRUNCATE de ce paquet n'interfèrent pas avec ceux du paquet product (schéma
// public), ces tests travaillent dans un schéma dédié (search_path), où
// db.Migrate crée toutes les tables. Les migrations ne doivent donc PAS
// qualifier les noms de tables par un schéma.

var _ Repository = (*PostgresRepository)(nil)

const testSchema = "movement_test"

// newTestPool ouvre un pool sur le schéma de test, applique les migrations et
// vide les tables, pour que chaque test parte d'une base propre.
func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := dbtest.URL(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	base, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("ouverture du pool : %v", err)
	}
	if _, err := base.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+testSchema); err != nil {
		base.Close()
		t.Fatalf("création du schéma %s : %v", testSchema, err)
	}
	base.Close()

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatalf("configuration du pool : %v", err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = testSchema
	cfg.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("ouverture du pool (schéma de test) : %v", err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connexion à PostgreSQL : %v", err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("db.Migrate : %v", err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("db.Migrate (second appel, idempotence) : %v", err)
	}
	// La troncature en cascade depuis products doit aussi vider movements (clé étrangère).
	if _, err := pool.Exec(ctx, "TRUNCATE products RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("TRUNCATE products : %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM movements").Scan(&n); err != nil {
		t.Fatalf("lecture de la table movements : %v", err)
	}
	if n != 0 {
		t.Fatalf("TRUNCATE products CASCADE devrait vider movements (reste %d lignes)", n)
	}
	return pool
}

// insertProduct crée un produit par SQL direct et renvoie son id.
func insertProduct(t *testing.T, pool *pgxpool.Pool, sku, name, unit string, threshold int) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(context.Background(),
		"INSERT INTO products (sku, name, unit, min_threshold) VALUES ($1, $2, $3, $4) RETURNING id",
		sku, name, unit, threshold).Scan(&id)
	if err != nil {
		t.Fatalf("insertion du produit %q : %v", sku, err)
	}
	return id
}

// sumInDB calcule le stock d'un produit directement en SQL.
func sumInDB(t *testing.T, pool *pgxpool.Pool, productID int64) int64 {
	t.Helper()
	var s int64
	err := pool.QueryRow(context.Background(),
		`SELECT COALESCE(SUM(CASE WHEN type = 'in' THEN quantity ELSE -quantity END), 0)::bigint
		   FROM movements WHERE product_id = $1`, productID).Scan(&s)
	if err != nil {
		t.Fatalf("somme des mouvements : %v", err)
	}
	return s
}

func mustCreateMovement(t *testing.T, r Repository, nm NewMovement) Movement {
	t.Helper()
	m, err := r.Create(context.Background(), nm)
	if err != nil {
		t.Fatalf("Create(%+v) : erreur inattendue %v", nm, err)
	}
	return m
}

func at(y int, mo time.Month, d, h int) *time.Time {
	v := time.Date(y, mo, d, h, 0, 0, 0, time.UTC)
	return &v
}

// ---------- persistance ----------

func TestPostgresRepository_CreateAndList(t *testing.T) {
	pool := newTestPool(t)
	r := NewPostgresRepository(pool)
	ctx := context.Background()
	a := insertProduct(t, pool, "A-1", "Produit A", "pièce", 0)
	b := insertProduct(t, pool, "B-1", "Produit B", "kg", 0)
	before := time.Now().Add(-time.Minute)

	paris := time.FixedZone("UTC+2", 2*3600)
	d := time.Date(2025, 4, 3, 10, 20, 30, 0, paris)
	m1, err := r.Create(ctx, NewMovement{ProductID: a, Type: TypeIn, Quantity: 1_000_000_000, Date: &d, Comment: "Réception n°1"})
	if err != nil {
		t.Fatalf("Create : erreur inattendue %v", err)
	}
	if m1.ID <= 0 {
		t.Errorf("ID = %d, attendu > 0", m1.ID)
	}
	if m1.ProductID != a || m1.Type != TypeIn || m1.Quantity != 1_000_000_000 || m1.Comment != "Réception n°1" {
		t.Errorf("mouvement = %+v", m1)
	}
	if !m1.Date.Equal(d) {
		t.Errorf("Date = %v, attendu l'instant %v", m1.Date, d)
	}
	if m1.CreatedAt.Before(before) || m1.CreatedAt.After(time.Now().Add(time.Minute)) {
		t.Errorf("CreatedAt = %v, attendu proche de maintenant", m1.CreatedAt)
	}

	m2 := mustCreateMovement(t, r, NewMovement{ProductID: a, Type: TypeOut, Quantity: 3, Date: at(2025, 5, 1, 8)})
	if m2.ID == m1.ID {
		t.Errorf("deux mouvements ont le même id %d", m2.ID)
	}
	if m2.Comment != "" {
		t.Errorf("Comment = %q, attendu vide (absent)", m2.Comment)
	}
	m3 := mustCreateMovement(t, r, NewMovement{ProductID: b, Type: TypeIn, Quantity: 2, Date: at(2025, 6, 1, 8)})

	t.Run("tous", func(t *testing.T) {
		list, err := r.List(ctx, nil)
		if err != nil {
			t.Fatalf("List : %v", err)
		}
		if len(list) != 3 {
			t.Fatalf("len = %d, attendu 3 : %+v", len(list), list)
		}
		byID := map[int64]Movement{}
		for _, m := range list {
			byID[m.ID] = m
		}
		got, ok := byID[m1.ID]
		if !ok {
			t.Fatalf("mouvement %d absent de la liste", m1.ID)
		}
		if got.ProductID != a || got.Type != TypeIn || got.Quantity != 1_000_000_000 ||
			got.Comment != "Réception n°1" || !got.Date.Equal(d) || !got.CreatedAt.Equal(m1.CreatedAt) {
			t.Errorf("mouvement relu = %+v, attendu %+v", got, m1)
		}
		if got := byID[m2.ID]; got.Type != TypeOut || got.Comment != "" {
			t.Errorf("sortie relue = %+v", got)
		}
	})

	t.Run("filtré", func(t *testing.T) {
		list, err := r.List(ctx, &b)
		if err != nil {
			t.Fatalf("List : %v", err)
		}
		if len(list) != 1 || list[0].ID != m3.ID {
			t.Errorf("List(b) = %+v, attendu uniquement %d", list, m3.ID)
		}
	})

	for _, pid := range []int64{9999, 0, -1} {
		t.Run(fmt.Sprintf("produit %d inexistant : liste vide", pid), func(t *testing.T) {
			list, err := r.List(ctx, &pid)
			if err != nil {
				t.Fatalf("List : erreur inattendue %v", err)
			}
			if list == nil || len(list) != 0 {
				t.Errorf("List = %#v, attendu une slice vide non nil", list)
			}
		})
	}
}

func TestPostgresRepository_List_Empty(t *testing.T) {
	pool := newTestPool(t)
	list, err := NewPostgresRepository(pool).List(context.Background(), nil)
	if err != nil {
		t.Fatalf("List : %v", err)
	}
	if list == nil || len(list) != 0 {
		t.Errorf("List = %#v, attendu une slice vide non nil", list)
	}
}

func TestPostgresRepository_Create_ProductNotFound(t *testing.T) {
	pool := newTestPool(t)
	r := NewPostgresRepository(pool)
	insertProduct(t, pool, "A-1", "A", "pièce", 0)

	for _, typ := range []Type{TypeIn, TypeOut} {
		t.Run(string(typ), func(t *testing.T) {
			// Pour une sortie, 404 passe avant 409.
			_, err := r.Create(context.Background(), NewMovement{ProductID: 4242, Type: typ, Quantity: 5, Date: at(2025, 1, 1, 0)})
			if !errors.Is(err, ErrProductNotFound) {
				t.Fatalf("erreur = %v, attendu ErrProductNotFound", err)
			}
		})
	}
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM movements").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("%d mouvement(s) enregistré(s), attendu 0", n)
	}
}

func TestPostgresRepository_Create_InsufficientStock(t *testing.T) {
	pool := newTestPool(t)
	r := NewPostgresRepository(pool)
	ctx := context.Background()
	pid := insertProduct(t, pool, "A-1", "A", "pièce", 0)

	if _, err := r.Create(ctx, NewMovement{ProductID: pid, Type: TypeOut, Quantity: 1, Date: at(2025, 1, 1, 0)}); !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("sortie sur stock nul : erreur = %v, attendu ErrInsufficientStock", err)
	}
	mustCreateMovement(t, r, NewMovement{ProductID: pid, Type: TypeIn, Quantity: 5, Date: at(2025, 3, 1, 0)})
	if _, err := r.Create(ctx, NewMovement{ProductID: pid, Type: TypeOut, Quantity: 6, Date: at(2025, 3, 2, 0)}); !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("sortie de 6 sur 5 : erreur = %v, attendu ErrInsufficientStock", err)
	}
	// Sortie datée AVANT l'entrée : le contrôle porte sur le stock total.
	mustCreateMovement(t, r, NewMovement{ProductID: pid, Type: TypeOut, Quantity: 5, Date: at(2025, 1, 15, 0)})
	if _, err := r.Create(ctx, NewMovement{ProductID: pid, Type: TypeOut, Quantity: 1, Date: at(2025, 3, 3, 0)}); !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("sortie sur stock épuisé : erreur = %v, attendu ErrInsufficientStock", err)
	}
	if s := sumInDB(t, pool, pid); s != 0 {
		t.Errorf("stock en base = %d, attendu 0", s)
	}
}

// ---------- tri (service + PostgreSQL) ----------

func TestPostgresService_ListSorted(t *testing.T) {
	pool := newTestPool(t)
	r := NewPostgresRepository(pool)
	svc := NewService(r, nil)
	ctx := context.Background()
	a := insertProduct(t, pool, "A-1", "A", "pièce", 0)
	b := insertProduct(t, pool, "B-1", "B", "pièce", 0)

	m1 := mustCreateMovement(t, r, NewMovement{ProductID: a, Type: TypeIn, Quantity: 5, Date: at(2025, 2, 1, 8)})
	m2 := mustCreateMovement(t, r, NewMovement{ProductID: b, Type: TypeIn, Quantity: 7, Date: at(2025, 3, 1, 8)})
	m3 := mustCreateMovement(t, r, NewMovement{ProductID: a, Type: TypeIn, Quantity: 3, Date: at(2025, 1, 1, 8)})
	m4 := mustCreateMovement(t, r, NewMovement{ProductID: a, Type: TypeOut, Quantity: 1, Date: at(2025, 2, 1, 8)}) // même date que m1

	tests := []struct {
		name string
		pid  *int64
		want []int64
	}{
		{"tous", nil, []int64{m2.ID, m4.ID, m1.ID, m3.ID}},
		{"produit A", &a, []int64{m4.ID, m1.ID, m3.ID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, err := svc.List(ctx, tt.pid)
			if err != nil {
				t.Fatalf("List : %v", err)
			}
			if len(list) != len(tt.want) {
				t.Fatalf("len = %d, attendu %d", len(list), len(tt.want))
			}
			for i, id := range tt.want {
				if list[i].ID != id {
					t.Errorf("List[%d].ID = %d, attendu %d (date décroissante puis id décroissant)", i, list[i].ID, id)
				}
			}
		})
	}
}

// ---------- stock et alertes ----------

func TestPostgresRepository_Stock(t *testing.T) {
	pool := newTestPool(t)
	r := NewPostgresRepository(pool)
	ctx := context.Background()

	c := insertProduct(t, pool, "C", "Câble", "m", 5)
	zero := insertProduct(t, pool, "zero", "Zéro", "pièce", 0)
	abc := insertProduct(t, pool, "abc", "Abc", "kg", 2)
	b1 := insertProduct(t, pool, "B-1", "Boulon", "boîte", 1)
	ab := insertProduct(t, pool, "AB", "Ab", "litre", 0)
	big := insertProduct(t, pool, "big", "Gros", "pièce", 0)

	d := at(2025, 1, 1, 0)
	mustCreateMovement(t, r, NewMovement{ProductID: c, Type: TypeIn, Quantity: 10, Date: d})
	mustCreateMovement(t, r, NewMovement{ProductID: c, Type: TypeOut, Quantity: 4, Date: d})
	mustCreateMovement(t, r, NewMovement{ProductID: abc, Type: TypeIn, Quantity: 3, Date: d})
	mustCreateMovement(t, r, NewMovement{ProductID: abc, Type: TypeOut, Quantity: 1, Date: d})
	mustCreateMovement(t, r, NewMovement{ProductID: ab, Type: TypeIn, Quantity: 7, Date: d})
	mustCreateMovement(t, r, NewMovement{ProductID: zero, Type: TypeIn, Quantity: 2, Date: d})
	mustCreateMovement(t, r, NewMovement{ProductID: zero, Type: TypeOut, Quantity: 2, Date: d})
	// Somme au-delà d'un int32 : le SQL doit sommer en bigint.
	for i := 0; i < 3; i++ {
		mustCreateMovement(t, r, NewMovement{ProductID: big, Type: TypeIn, Quantity: 1_000_000_000, Date: d})
	}

	type row struct {
		id        int64
		sku, name string
		unit      string
		threshold int
		qty       int64
		below     bool
	}
	want := []row{
		{ab, "AB", "Ab", "litre", 0, 7, false},
		{abc, "abc", "Abc", "kg", 2, 2, true},
		{b1, "B-1", "Boulon", "boîte", 1, 0, true},
		{big, "big", "Gros", "pièce", 0, 3_000_000_000, false},
		{c, "C", "Câble", "m", 5, 6, false},
		{zero, "zero", "Zéro", "pièce", 0, 0, false},
	}

	t.Run("dépôt : quantités calculées en SQL, produits sans mouvement inclus", func(t *testing.T) {
		levels, err := r.Stock(ctx)
		if err != nil {
			t.Fatalf("Stock : %v", err)
		}
		if len(levels) != len(want) {
			t.Fatalf("len = %d, attendu %d : %+v", len(levels), len(want), levels)
		}
		byID := map[int64]StockLevel{}
		for _, l := range levels {
			byID[l.ProductID] = l
		}
		for _, w := range want {
			g, ok := byID[w.id]
			if !ok {
				t.Errorf("produit %s absent du stock", w.sku)
				continue
			}
			if g.SKU != w.sku || g.Name != w.name || g.Unit != w.unit || g.MinThreshold != w.threshold || g.Quantity != w.qty {
				t.Errorf("Stock(%s) = %+v, attendu %+v", w.sku, g, w)
			}
		}
	})

	svc := NewService(r, nil)

	t.Run("service : tri par SKU sans casse et belowThreshold", func(t *testing.T) {
		levels, err := svc.Stock(ctx)
		if err != nil {
			t.Fatalf("Stock : %v", err)
		}
		if len(levels) != len(want) {
			t.Fatalf("len = %d, attendu %d", len(levels), len(want))
		}
		for i, w := range want {
			g := levels[i]
			if g.ProductID != w.id || g.SKU != w.sku || g.Quantity != w.qty || g.BelowThreshold != w.below {
				t.Errorf("Stock[%d] = %+v, attendu %+v", i, g, w)
			}
		}
	})

	t.Run("service : alertes", func(t *testing.T) {
		alerts, err := svc.Alerts(ctx)
		if err != nil {
			t.Fatalf("Alerts : %v", err)
		}
		wantSKUs := []string{"abc", "B-1"}
		if len(alerts) != len(wantSKUs) {
			t.Fatalf("Alerts = %+v, attendu %v", alerts, wantSKUs)
		}
		for i, sku := range wantSKUs {
			if alerts[i].SKU != sku || !alerts[i].BelowThreshold {
				t.Errorf("Alerts[%d] = %+v, attendu %s avec belowThreshold", i, alerts[i], sku)
			}
		}
	})
}

func TestPostgresRepository_Stock_Empty(t *testing.T) {
	pool := newTestPool(t)
	levels, err := NewPostgresRepository(pool).Stock(context.Background())
	if err != nil {
		t.Fatalf("Stock : %v", err)
	}
	if len(levels) != 0 {
		t.Errorf("Stock = %+v, attendu vide", levels)
	}
}

// ---------- concurrence ----------

// TestPostgresService_ConcurrentOutflows lance des sorties SIMULTANÉES sur un
// même produit et vérifie que le stock ne devient jamais négatif : le nombre
// exact de sorties acceptées, les autres refusées avec ErrInsufficientStock,
// aucune autre erreur (pas de deadlock ni d'échec de sérialisation non géré).
func TestPostgresService_ConcurrentOutflows(t *testing.T) {
	tests := []struct {
		name        string
		initialIns  []int64 // entrées préalables (séquentielles)
		outs        int     // nombre de sorties simultanées
		outQty      int64
		wantSuccess int
		wantFinal   int64
	}{
		{name: "une entrée de 10, 20 sorties de 1", initialIns: []int64{10}, outs: 20, outQty: 1, wantSuccess: 10, wantFinal: 0},
		{name: "10 entrées de 1, 20 sorties de 1", initialIns: []int64{1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, outs: 20, outQty: 1, wantSuccess: 10, wantFinal: 0},
		{name: "une entrée de 10, 20 sorties de 3", initialIns: []int64{10}, outs: 20, outQty: 3, wantSuccess: 3, wantFinal: 1},
	}
	const rounds = 3

	for _, tt := range tests {
		for round := 1; round <= rounds; round++ {
			t.Run(fmt.Sprintf("%s (tour %d)", tt.name, round), func(t *testing.T) {
				pool := newTestPool(t)
				svc := NewService(NewPostgresRepository(pool), nil)
				pid := insertProduct(t, pool, "CONC-1", "Concurrence", "pièce", 0)
				for _, q := range tt.initialIns {
					if _, err := svc.Create(context.Background(), NewMovement{ProductID: pid, Type: TypeIn, Quantity: q}); err != nil {
						t.Fatalf("entrée initiale : %v", err)
					}
				}

				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()

				// Surveillance : la somme en base ne doit jamais être négative pendant la rafale.
				stopWatch := make(chan struct{})
				watchDone := make(chan int64)
				go func() {
					minSeen := int64(1 << 62)
					for {
						select {
						case <-stopWatch:
							watchDone <- minSeen
							return
						default:
						}
						var s int64
						if err := pool.QueryRow(ctx,
							`SELECT COALESCE(SUM(CASE WHEN type = 'in' THEN quantity ELSE -quantity END), 0)::bigint
							   FROM movements WHERE product_id = $1`, pid).Scan(&s); err == nil && s < minSeen {
							minSeen = s
						}
					}
				}()

				start := make(chan struct{})
				var wg sync.WaitGroup
				errs := make([]error, tt.outs)
				for i := 0; i < tt.outs; i++ {
					wg.Add(1)
					go func(i int) {
						defer wg.Done()
						<-start // barrière : toutes les goroutines partent ensemble
						_, errs[i] = svc.Create(ctx, NewMovement{ProductID: pid, Type: TypeOut, Quantity: tt.outQty})
					}(i)
				}
				close(start)
				wg.Wait()
				close(stopWatch)
				minSeen := <-watchDone

				success, insufficient := 0, 0
				for i, err := range errs {
					switch {
					case err == nil:
						success++
					case errors.Is(err, ErrInsufficientStock):
						insufficient++
					default:
						t.Errorf("sortie %d : erreur inattendue %v (seule ErrInsufficientStock est admise)", i, err)
					}
				}
				if success != tt.wantSuccess {
					t.Errorf("sorties acceptées = %d, attendu exactement %d", success, tt.wantSuccess)
				}
				if insufficient != tt.outs-tt.wantSuccess {
					t.Errorf("sorties refusées (stock insuffisant) = %d, attendu %d", insufficient, tt.outs-tt.wantSuccess)
				}
				if minSeen < 0 {
					t.Errorf("la somme en base est devenue négative pendant la rafale (min observé %d)", minSeen)
				}

				final := sumInDB(t, pool, pid)
				if final != tt.wantFinal {
					t.Errorf("stock final en base = %d, attendu %d", final, tt.wantFinal)
				}
				if final < 0 {
					t.Errorf("stock final négatif : %d", final)
				}
				var outRows int
				if err := pool.QueryRow(context.Background(),
					"SELECT count(*) FROM movements WHERE product_id = $1 AND type = 'out'", pid).Scan(&outRows); err != nil {
					t.Fatal(err)
				}
				if outRows != success {
					t.Errorf("%d sorties en base, attendu %d (une par succès)", outRows, success)
				}

				levels, err := svc.Stock(context.Background())
				if err != nil {
					t.Fatalf("Stock : %v", err)
				}
				if len(levels) != 1 || levels[0].Quantity != tt.wantFinal {
					t.Errorf("Stock = %+v, attendu quantité %d", levels, tt.wantFinal)
				}
			})
		}
	}
}

// Entrées et sorties simultanées : le stock final est cohérent et jamais négatif.
func TestPostgresService_ConcurrentInsAndOuts(t *testing.T) {
	pool := newTestPool(t)
	svc := NewService(NewPostgresRepository(pool), nil)
	pid := insertProduct(t, pool, "CONC-2", "Concurrence mixte", "pièce", 0)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const ins, outs = 10, 20
	start := make(chan struct{})
	var wg sync.WaitGroup
	inErrs := make([]error, ins)
	outErrs := make([]error, outs)
	for i := 0; i < ins; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, inErrs[i] = svc.Create(ctx, NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1})
		}(i)
	}
	for i := 0; i < outs; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, outErrs[i] = svc.Create(ctx, NewMovement{ProductID: pid, Type: TypeOut, Quantity: 1})
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range inErrs {
		if err != nil {
			t.Errorf("entrée %d : erreur inattendue %v", i, err)
		}
	}
	okOuts := 0
	for i, err := range outErrs {
		switch {
		case err == nil:
			okOuts++
		case errors.Is(err, ErrInsufficientStock):
		default:
			t.Errorf("sortie %d : erreur inattendue %v", i, err)
		}
	}
	if okOuts > ins {
		t.Errorf("%d sorties acceptées pour %d entrées : stock négatif", okOuts, ins)
	}
	final := sumInDB(t, pool, pid)
	if final != int64(ins-okOuts) {
		t.Errorf("stock final = %d, attendu %d (%d entrées - %d sorties acceptées)", final, ins-okOuts, ins, okOuts)
	}
	if final < 0 {
		t.Errorf("stock final négatif : %d", final)
	}
}

// ---------- valeurs refusées avant la base ----------

// countMovements compte les mouvements en base (tous produits).
func countMovements(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM movements").Scan(&n); err != nil {
		t.Fatalf("comptage des mouvements : %v", err)
	}
	return n
}

// Un commentaire contenant U+0000 est refusé par le service (ErrInvalidInput)
// et n'atteint jamais PostgreSQL (qui répondrait SQLSTATE 22021, soit un 500).
func TestPostgresService_CommentWithNUL_NeverReachesDB(t *testing.T) {
	pool := newTestPool(t)
	svc := NewService(NewPostgresRepository(pool), nil)
	pid := insertProduct(t, pool, "NUL-1", "Produit", "pièce", 0)

	for _, c := range []string{"a\u0000b", "\u0000", "  \u0000  "} {
		_, err := svc.Create(context.Background(), NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Comment: c})
		if !errors.Is(err, ErrInvalidInput) {
			t.Errorf("Create(comment=%q) : erreur = %v, attendu ErrInvalidInput", c, err)
		}
	}
	if n := countMovements(t, pool); n != 0 {
		t.Errorf("%d mouvement(s) en base, attendu 0", n)
	}
}

// Une date antérieure à 1900 (en UTC) est refusée avant la base ; sinon
// PostgreSQL l'enregistrerait et rendrait GET /movements insérialisable.
func TestPostgresService_DateBefore1900_NeverReachesDB(t *testing.T) {
	pool := newTestPool(t)
	repo := NewPostgresRepository(pool)
	svc := NewService(repo, nil)
	pid := insertProduct(t, pool, "DATE-1", "Produit", "pièce", 0)

	for _, s := range []string{"0000-01-01T00:00:00+01:00", "0001-01-01T00:00:00Z", "1899-12-31T23:59:59.999999Z", "1900-01-01T00:30:00+01:00"} {
		d, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatalf("date de test %q : %v", s, err)
		}
		_, err = svc.Create(context.Background(), NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Date: &d})
		if !errors.Is(err, ErrInvalidInput) {
			t.Errorf("Create(date=%s) : erreur = %v, attendu ErrInvalidInput", s, err)
		}
	}
	if n := countMovements(t, pool); n != 0 {
		t.Errorf("%d mouvement(s) en base, attendu 0", n)
	}

	// La borne exacte est acceptée et relue à l'identique.
	edge := time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)
	m, err := svc.Create(context.Background(), NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Date: &edge})
	if err != nil {
		t.Fatalf("Create(date=1900-01-01T00:00:00Z) : %v", err)
	}
	if !m.Date.Equal(edge) {
		t.Errorf("Date = %v, attendu %v", m.Date, edge)
	}
	list, err := repo.List(context.Background(), nil)
	if err != nil {
		t.Fatalf("List : %v", err)
	}
	if len(list) != 1 || !list[0].Date.Equal(edge) {
		t.Errorf("List = %+v, attendu un mouvement daté %v", list, edge)
	}
}

// ---------- concurrence : suppression du produit / création de mouvements ----------

// TestPostgres_ConcurrentDeleteProductAndCreateMovements lance en parallèle des
// créations de mouvements et la suppression du produit, sur plusieurs tours, et
// vérifie qu'aucun état incohérent n'est possible :
//   - chaque création réussit ou renvoie ErrProductNotFound (aucune autre erreur) ;
//   - la suppression réussit si et seulement si aucun mouvement n'a été créé,
//     sinon elle échoue par violation de clé étrangère (23503 en SQL direct,
//     ErrHasMovements via product.PostgresRepository) ;
//   - si la suppression échoue, aucune création n'a pu voir le produit absent ;
//   - il ne reste jamais de mouvement orphelin.
func TestPostgres_ConcurrentDeleteProductAndCreateMovements(t *testing.T) {
	deleters := []struct {
		name string
		// del supprime le produit ; fkViolation dit si l'erreur est celle attendue
		// quand le produit a des mouvements.
		del         func(ctx context.Context, pool *pgxpool.Pool, id int64) error
		fkViolation func(err error) bool
	}{
		{
			name: "DELETE SQL direct en transaction",
			del: func(ctx context.Context, pool *pgxpool.Pool, id int64) error {
				tx, err := pool.Begin(ctx)
				if err != nil {
					return err
				}
				defer tx.Rollback(ctx) //nolint:errcheck
				tag, err := tx.Exec(ctx, "DELETE FROM products WHERE id = $1", id)
				if err != nil {
					return err
				}
				if tag.RowsAffected() != 1 {
					return fmt.Errorf("DELETE : %d ligne(s) supprimée(s), attendu 1", tag.RowsAffected())
				}
				return tx.Commit(ctx)
			},
			fkViolation: func(err error) bool {
				var pgErr *pgconn.PgError
				return errors.As(err, &pgErr) && pgErr.Code == "23503"
			},
		},
		{
			name: "product.PostgresRepository.Delete",
			del: func(ctx context.Context, pool *pgxpool.Pool, id int64) error {
				return product.NewPostgresRepository(pool).Delete(ctx, id)
			},
			fkViolation: func(err error) bool { return errors.Is(err, product.ErrHasMovements) },
		},
	}
	const (
		rounds    = 8
		creations = 8
	)

	for _, d := range deleters {
		for round := 0; round < rounds; round++ {
			t.Run(fmt.Sprintf("%s (tour %d)", d.name, round+1), func(t *testing.T) {
				pool := newTestPool(t)
				svc := NewService(NewPostgresRepository(pool), nil)
				pid := insertProduct(t, pool, "DEL-1", "Suppression concurrente", "pièce", 0)

				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()

				start := make(chan struct{})
				var wg sync.WaitGroup
				createErrs := make([]error, creations)
				for i := 0; i < creations; i++ {
					wg.Add(1)
					go func(i int) {
						defer wg.Done()
						<-start
						_, createErrs[i] = svc.Create(ctx, NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1})
					}(i)
				}
				var delErr error
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-start
					// Décalage variable : la suppression part tantôt avant, tantôt
					// pendant la rafale de créations.
					time.Sleep(time.Duration(round%4) * time.Millisecond)
					delErr = d.del(ctx, pool, pid)
				}()
				close(start)
				wg.Wait()

				success, notFound := 0, 0
				for i, err := range createErrs {
					switch {
					case err == nil:
						success++
					case errors.Is(err, ErrProductNotFound):
						notFound++
					default:
						t.Errorf("création %d : erreur inattendue %v (seule ErrProductNotFound est admise)", i, err)
					}
				}

				var productRows int
				if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM products WHERE id = $1", pid).Scan(&productRows); err != nil {
					t.Fatal(err)
				}
				var movementRows int
				if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM movements WHERE product_id = $1", pid).Scan(&movementRows); err != nil {
					t.Fatal(err)
				}
				var orphans int
				if err := pool.QueryRow(context.Background(),
					`SELECT count(*) FROM movements m WHERE NOT EXISTS (SELECT 1 FROM products p WHERE p.id = m.product_id)`).Scan(&orphans); err != nil {
					t.Fatal(err)
				}

				if orphans != 0 {
					t.Errorf("%d mouvement(s) orphelin(s) en base", orphans)
				}
				if movementRows != success {
					t.Errorf("%d mouvement(s) en base, attendu %d (un par création réussie)", movementRows, success)
				}
				switch {
				case delErr == nil:
					if success != 0 {
						t.Errorf("suppression réussie alors que %d mouvement(s) ont été créés", success)
					}
					if productRows != 0 {
						t.Errorf("suppression réussie mais le produit existe encore")
					}
				case d.fkViolation(delErr):
					if success == 0 {
						t.Errorf("suppression refusée (%v) alors qu'aucun mouvement n'a été créé", delErr)
					}
					if notFound != 0 {
						t.Errorf("%d création(s) ont renvoyé ErrProductNotFound alors que le produit n'a pas été supprimé", notFound)
					}
					if productRows != 1 {
						t.Errorf("suppression refusée mais le produit a disparu")
					}
				default:
					t.Errorf("suppression : erreur inattendue %v (attendu succès ou violation de clé étrangère)", delErr)
				}
				t.Logf("créations réussies = %d, produit introuvable = %d, suppression : %v", success, notFound, delErr)
			})
		}
	}
}
