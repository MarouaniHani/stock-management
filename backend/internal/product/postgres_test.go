package product

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarouaniHani/stock-management/backend/internal/db"
	"github.com/MarouaniHani/stock-management/backend/internal/dbtest"
)

// Tests d'intégration du dépôt PostgreSQL des produits.
// Ils nécessitent la base de test : TEST_DATABASE_URL doit être défini, sinon ils
// sont ignorés (voir le paquet dbtest ; jamais DATABASE_URL ni la base app).
//
//	TEST_DATABASE_URL=postgres://app:app@localhost:5432/app_test?sslmode=disable

var _ Repository = (*PostgresRepository)(nil)

// newTestPostgresRepository ouvre un pool, applique les migrations et vide la
// table products, pour que chaque test parte d'une base propre.
func newTestPostgresRepository(t *testing.T) *PostgresRepository {
	t.Helper()
	url := dbtest.URL(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("ouverture du pool : %v", err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connexion à PostgreSQL : %v", err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("db.Migrate : %v", err)
	}
	// Une seconde migration doit être sans effet (idempotence).
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("db.Migrate (second appel, idempotence) : %v", err)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE products RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("TRUNCATE products : %v", err)
	}
	return NewPostgresRepository(pool)
}

func mustCreate(t *testing.T, r Repository, np NewProduct) Product {
	t.Helper()
	p, err := r.Create(context.Background(), np)
	if err != nil {
		t.Fatalf("Create(%+v) : erreur inattendue %v", np, err)
	}
	return p
}

func TestPostgresRepository_Create(t *testing.T) {
	r := newTestPostgresRepository(t)
	ctx := context.Background()
	before := time.Now().Add(-time.Minute)

	np := NewProduct{SKU: "VIS-M6-Inox", Name: "Vis M6 inox", Unit: "pièce", MinThreshold: 25}
	p, err := r.Create(ctx, np)
	if err != nil {
		t.Fatalf("Create : erreur inattendue %v", err)
	}
	if p.ID <= 0 {
		t.Errorf("ID = %d, attendu > 0", p.ID)
	}
	if p.CreatedAt.IsZero() {
		t.Error("CreatedAt est nul, attendu une date de création")
	}
	if p.CreatedAt.Before(before) || p.CreatedAt.After(time.Now().Add(time.Minute)) {
		t.Errorf("CreatedAt = %v, attendu proche de maintenant", p.CreatedAt)
	}
	if p.SKU != "VIS-M6-Inox" {
		t.Errorf("SKU = %q, attendu %q (casse conservée)", p.SKU, "VIS-M6-Inox")
	}
	if p.Name != np.Name || p.Unit != np.Unit || p.MinThreshold != np.MinThreshold {
		t.Errorf("champs = %+v, attendu %+v", p, np)
	}

	// Un second produit reçoit un id différent.
	p2 := mustCreate(t, r, NewProduct{SKU: "ECROU-M6", Name: "Écrou M6", Unit: "pièce", MinThreshold: 0})
	if p2.ID <= 0 || p2.ID == p.ID {
		t.Errorf("second ID = %d, attendu > 0 et différent de %d", p2.ID, p.ID)
	}
	if p2.MinThreshold != 0 {
		t.Errorf("MinThreshold = %d, attendu 0", p2.MinThreshold)
	}
}

func TestPostgresRepository_CreateDuplicateSKU(t *testing.T) {
	tests := []struct {
		name   string
		first  string
		second string
	}{
		{"même casse", "ABC-1", "ABC-1"},
		{"majuscules puis minuscules", "ABC-1", "abc-1"},
		{"casse mixte", "abc-1", "Abc-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newTestPostgresRepository(t)
			ctx := context.Background()
			mustCreate(t, r, NewProduct{SKU: tt.first, Name: "Premier", Unit: "pièce", MinThreshold: 1})

			_, err := r.Create(ctx, NewProduct{SKU: tt.second, Name: "Second", Unit: "kg", MinThreshold: 2})
			if !errors.Is(err, ErrDuplicateSKU) {
				t.Fatalf("Create(%q) après %q : erreur = %v, attendu ErrDuplicateSKU", tt.second, tt.first, err)
			}

			list, err := r.List(ctx)
			if err != nil {
				t.Fatalf("List : %v", err)
			}
			if len(list) != 1 || list[0].SKU != tt.first || list[0].Name != "Premier" {
				t.Errorf("List = %+v, attendu uniquement le premier produit inchangé", list)
			}
		})
	}
}

func TestPostgresRepository_Get(t *testing.T) {
	r := newTestPostgresRepository(t)
	ctx := context.Background()
	created := mustCreate(t, r, NewProduct{SKU: "Ciment-25", Name: "Ciment 25 kg", Unit: "sac", MinThreshold: 10})

	t.Run("existant", func(t *testing.T) {
		got, err := r.Get(ctx, created.ID)
		if err != nil {
			t.Fatalf("Get : erreur inattendue %v", err)
		}
		if got.ID != created.ID || got.SKU != created.SKU || got.Name != created.Name ||
			got.Unit != created.Unit || got.MinThreshold != created.MinThreshold {
			t.Errorf("Get = %+v, attendu %+v", got, created)
		}
		if !got.CreatedAt.Equal(created.CreatedAt) {
			t.Errorf("CreatedAt = %v, attendu %v", got.CreatedAt, created.CreatedAt)
		}
	})

	t.Run("inexistant", func(t *testing.T) {
		_, err := r.Get(ctx, created.ID+1000)
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("Get(id inexistant) : erreur = %v, attendu ErrNotFound", err)
		}
	})
}

func TestPostgresRepository_Update(t *testing.T) {
	base := NewProduct{SKU: "Peinture-B", Name: "Peinture blanche", Unit: "litre", MinThreshold: 5}

	tests := []struct {
		name   string
		update ProductUpdate
		want   func(p Product) Product
	}{
		{
			name:   "aucun champ : rien ne change",
			update: ProductUpdate{},
			want:   func(p Product) Product { return p },
		},
		{
			name:   "nom seul",
			update: ProductUpdate{Name: strPtr("Peinture blanche mate")},
			want:   func(p Product) Product { p.Name = "Peinture blanche mate"; return p },
		},
		{
			name:   "unité seule",
			update: ProductUpdate{Unit: strPtr("pot")},
			want:   func(p Product) Product { p.Unit = "pot"; return p },
		},
		{
			name:   "seuil seul, mis à zéro",
			update: ProductUpdate{MinThreshold: intPtr(0)},
			want:   func(p Product) Product { p.MinThreshold = 0; return p },
		},
		{
			name:   "tous les champs",
			update: ProductUpdate{Name: strPtr("Peinture"), Unit: strPtr("bidon"), MinThreshold: intPtr(12)},
			want: func(p Product) Product {
				p.Name, p.Unit, p.MinThreshold = "Peinture", "bidon", 12
				return p
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newTestPostgresRepository(t)
			ctx := context.Background()
			created := mustCreate(t, r, base)
			want := tt.want(created)

			got, err := r.Update(ctx, created.ID, tt.update)
			if err != nil {
				t.Fatalf("Update : erreur inattendue %v", err)
			}
			assertSameProduct(t, "Update", got, want)

			// La modification est bien persistée.
			stored, err := r.Get(ctx, created.ID)
			if err != nil {
				t.Fatalf("Get après Update : %v", err)
			}
			assertSameProduct(t, "Get après Update", stored, want)
		})
	}

	t.Run("id inexistant", func(t *testing.T) {
		r := newTestPostgresRepository(t)
		_, err := r.Update(context.Background(), 4242, ProductUpdate{Name: strPtr("x")})
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("Update(id inexistant) : erreur = %v, attendu ErrNotFound", err)
		}
	})

	t.Run("id inexistant sans champ", func(t *testing.T) {
		r := newTestPostgresRepository(t)
		_, err := r.Update(context.Background(), 4242, ProductUpdate{})
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("Update(id inexistant, vide) : erreur = %v, attendu ErrNotFound", err)
		}
	})
}

func assertSameProduct(t *testing.T, label string, got, want Product) {
	t.Helper()
	if got.ID != want.ID || got.SKU != want.SKU || got.Name != want.Name ||
		got.Unit != want.Unit || got.MinThreshold != want.MinThreshold {
		t.Errorf("%s = %+v, attendu %+v", label, got, want)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("%s : CreatedAt = %v, attendu %v (inchangé)", label, got.CreatedAt, want.CreatedAt)
	}
}

func TestPostgresRepository_Delete(t *testing.T) {
	t.Run("existant puis Get", func(t *testing.T) {
		r := newTestPostgresRepository(t)
		ctx := context.Background()
		keep := mustCreate(t, r, NewProduct{SKU: "GARDE", Name: "Gardé", Unit: "pièce", MinThreshold: 0})
		del := mustCreate(t, r, NewProduct{SKU: "SUPPR", Name: "Supprimé", Unit: "pièce", MinThreshold: 0})

		if err := r.Delete(ctx, del.ID); err != nil {
			t.Fatalf("Delete : erreur inattendue %v", err)
		}
		if _, err := r.Get(ctx, del.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("Get après Delete : erreur = %v, attendu ErrNotFound", err)
		}
		if _, err := r.Get(ctx, keep.ID); err != nil {
			t.Errorf("Get de l'autre produit : erreur inattendue %v", err)
		}
		// Supprimer deux fois : la seconde fois, le produit est absent.
		if err := r.Delete(ctx, del.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("second Delete : erreur = %v, attendu ErrNotFound", err)
		}
		// Le SKU libéré peut être réutilisé.
		if _, err := r.Create(ctx, NewProduct{SKU: "suppr", Name: "Nouveau", Unit: "pièce"}); err != nil {
			t.Errorf("Create avec le SKU d'un produit supprimé : erreur inattendue %v", err)
		}
	})

	t.Run("id inexistant", func(t *testing.T) {
		r := newTestPostgresRepository(t)
		if err := r.Delete(context.Background(), 4242); !errors.Is(err, ErrNotFound) {
			t.Errorf("Delete(id inexistant) : erreur = %v, attendu ErrNotFound", err)
		}
	})

	// Un produit qui a des mouvements de stock ne peut pas être supprimé (409).
	// Le mouvement est inséré par SQL direct dans la table movements (migration
	// des mouvements : colonnes product_id, type, quantity, date).
	t.Run("produit avec mouvements", func(t *testing.T) {
		r := newTestPostgresRepository(t)
		ctx := context.Background()
		withMvt := mustCreate(t, r, NewProduct{SKU: "AVEC-MVT", Name: "Avec mouvement", Unit: "pièce", MinThreshold: 0})
		without := mustCreate(t, r, NewProduct{SKU: "SANS-MVT", Name: "Sans mouvement", Unit: "pièce", MinThreshold: 0})

		if _, err := r.pool.Exec(ctx,
			"INSERT INTO movements (product_id, type, quantity, date) VALUES ($1, 'in', 5, now())",
			withMvt.ID); err != nil {
			t.Fatalf("insertion d'un mouvement : %v", err)
		}

		if err := r.Delete(ctx, withMvt.ID); !errors.Is(err, ErrHasMovements) {
			t.Fatalf("Delete(produit avec mouvements) : erreur = %v, attendu ErrHasMovements", err)
		}
		// Le produit et son mouvement sont toujours là.
		if _, err := r.Get(ctx, withMvt.ID); err != nil {
			t.Errorf("Get après refus de suppression : erreur inattendue %v", err)
		}
		var n int
		if err := r.pool.QueryRow(ctx, "SELECT count(*) FROM movements WHERE product_id = $1", withMvt.ID).Scan(&n); err != nil {
			t.Fatalf("comptage des mouvements : %v", err)
		}
		if n != 1 {
			t.Errorf("%d mouvement(s) pour le produit, attendu 1 (aucune suppression en cascade)", n)
		}
		// Un autre produit sans mouvement reste supprimable.
		if err := r.Delete(ctx, without.ID); err != nil {
			t.Errorf("Delete(produit sans mouvement) : erreur inattendue %v", err)
		}
		// Un id inexistant reste ErrNotFound.
		if err := r.Delete(ctx, 4242); !errors.Is(err, ErrNotFound) {
			t.Errorf("Delete(id inexistant) : erreur = %v, attendu ErrNotFound", err)
		}
	})
}

func TestPostgresRepository_List(t *testing.T) {
	t.Run("vide", func(t *testing.T) {
		r := newTestPostgresRepository(t)
		list, err := r.List(context.Background())
		if err != nil {
			t.Fatalf("List : erreur inattendue %v", err)
		}
		if list == nil {
			t.Error("List = nil, attendu une slice vide non nil")
		}
		if len(list) != 0 {
			t.Errorf("len(List) = %d, attendu 0", len(list))
		}
	})

	t.Run("triée par SKU sans tenir compte de la casse", func(t *testing.T) {
		r := newTestPostgresRepository(t)
		ctx := context.Background()
		// Insertion volontairement dans le désordre, avec des casses mélangées.
		// Un tri sensible à la casse donnerait B-2, C-3, a-1, d-4.
		for _, np := range []NewProduct{
			{SKU: "d-4", Name: "D", Unit: "pièce", MinThreshold: 4},
			{SKU: "B-2", Name: "B", Unit: "kg", MinThreshold: 2},
			{SKU: "a-1", Name: "A", Unit: "litre", MinThreshold: 1},
			{SKU: "C-3", Name: "C", Unit: "sac", MinThreshold: 3},
		} {
			mustCreate(t, r, np)
		}

		list, err := r.List(ctx)
		if err != nil {
			t.Fatalf("List : erreur inattendue %v", err)
		}
		want := []string{"a-1", "B-2", "C-3", "d-4"}
		if len(list) != len(want) {
			t.Fatalf("len(List) = %d, attendu %d : %+v", len(list), len(want), list)
		}
		for i, sku := range want {
			if list[i].SKU != sku {
				t.Errorf("List[%d].SKU = %q, attendu %q (ordre complet : %v)", i, list[i].SKU, sku, skus(list))
			}
			if list[i].ID <= 0 || list[i].CreatedAt.IsZero() || list[i].Name == "" || list[i].Unit == "" {
				t.Errorf("List[%d] incomplet : %+v", i, list[i])
			}
		}
		if list[0].Name != "A" || list[0].Unit != "litre" || list[0].MinThreshold != 1 {
			t.Errorf("List[0] = %+v, champs attendus Name=A Unit=litre MinThreshold=1", list[0])
		}
	})
}

func skus(ps []Product) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.SKU
	}
	return out
}

// Une valeur contenant U+0000 est refusée par le service (ErrInvalidInput) et
// n'atteint jamais PostgreSQL (qui répondrait SQLSTATE 22021, soit un 500).
func TestPostgresService_RejectsNUL_NeverReachesDB(t *testing.T) {
	repo := newTestPostgresRepository(t)
	svc := NewService(repo)
	ctx := context.Background()

	creates := []NewProduct{
		{SKU: "NUL\u0000SKU", Name: "Vis", Unit: "pièce"},
		{SKU: "NUL-NAME", Name: "Vis\u0000", Unit: "pièce"},
		{SKU: "NUL-UNIT", Name: "Vis", Unit: " \u0000 "},
	}
	for _, np := range creates {
		if _, err := svc.Create(ctx, np); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("Create(%+q) : erreur = %v, attendu ErrInvalidInput", []string{np.SKU, np.Name, np.Unit}, err)
		}
	}
	var n int
	if err := repo.pool.QueryRow(ctx, "SELECT count(*) FROM products").Scan(&n); err != nil {
		t.Fatalf("comptage des produits : %v", err)
	}
	if n != 0 {
		t.Errorf("%d produit(s) en base, attendu 0", n)
	}

	p := mustCreate(t, repo, NewProduct{SKU: "VIS-001", Name: "Vis", Unit: "pièce", MinThreshold: 5})
	updates := []ProductUpdate{
		{Name: strPtr("Vis\u0000inox")},
		{Unit: strPtr("\u0000")},
		{Name: strPtr("Vis inox"), Unit: strPtr("kg\u0000")},
	}
	for _, u := range updates {
		if _, err := svc.Update(ctx, p.ID, u); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("Update : erreur = %v, attendu ErrInvalidInput", err)
		}
	}
	got, err := repo.Get(ctx, p.ID)
	if err != nil {
		t.Fatalf("Get : %v", err)
	}
	assertSameProduct(t, "après modifications refusées", got, p)
}

// minThreshold : 2147483647 (maximum du contrat, limite de la colonne integer)
// s'enregistre et se relit ; 2147483648 est refusé par le service
// (ErrInvalidInput) et n'atteint jamais PostgreSQL (qui répondrait SQLSTATE 22003, soit un 500).
func TestPostgresService_ThresholdUpperBound(t *testing.T) {
	repo := newTestPostgresRepository(t)
	svc := NewService(repo)
	ctx := context.Background()

	// création à la borne
	p, err := svc.Create(ctx, NewProduct{SKU: "SEUIL-MAX", Name: "Seuil max", Unit: "pièce", MinThreshold: 2147483647})
	if err != nil {
		t.Fatalf("Create avec minThreshold=2147483647 : erreur inattendue %v", err)
	}
	got, err := repo.Get(ctx, p.ID)
	if err != nil {
		t.Fatalf("Get : %v", err)
	}
	if got.MinThreshold != 2147483647 {
		t.Errorf("minThreshold relu = %d, attendu 2147483647", got.MinThreshold)
	}

	// création au-delà de la borne : refusée avant la base
	for _, v := range []int{2147483648, 9223372036854775807} {
		if _, err := svc.Create(ctx, NewProduct{SKU: "SEUIL-TROP", Name: "Trop", Unit: "pièce", MinThreshold: v}); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("Create(minThreshold=%d) : erreur = %v, attendu ErrInvalidInput (pas d'erreur PostgreSQL 22003)", v, err)
		}
	}
	var n int
	if err := repo.pool.QueryRow(ctx, "SELECT count(*) FROM products").Scan(&n); err != nil {
		t.Fatalf("comptage des produits : %v", err)
	}
	if n != 1 {
		t.Errorf("%d produit(s) en base, attendu 1", n)
	}

	// modification à la borne
	q := mustCreate(t, repo, NewProduct{SKU: "SEUIL-UPD", Name: "Vis", Unit: "pièce", MinThreshold: 5})
	updated, err := svc.Update(ctx, q.ID, ProductUpdate{MinThreshold: intPtr(2147483647)})
	if err != nil {
		t.Fatalf("Update avec minThreshold=2147483647 : erreur inattendue %v", err)
	}
	got, err = repo.Get(ctx, q.ID)
	if err != nil {
		t.Fatalf("Get : %v", err)
	}
	if updated.MinThreshold != 2147483647 || got.MinThreshold != 2147483647 {
		t.Errorf("minThreshold renvoyé = %d, relu = %d, attendu 2147483647", updated.MinThreshold, got.MinThreshold)
	}

	// modification au-delà de la borne : refusée, produit inchangé
	for _, u := range []ProductUpdate{
		{MinThreshold: intPtr(2147483648)},
		{Name: strPtr("Vis inox"), MinThreshold: intPtr(9223372036854775807)},
	} {
		if _, err := svc.Update(ctx, q.ID, u); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("Update(minThreshold=%d) : erreur = %v, attendu ErrInvalidInput (pas d'erreur PostgreSQL 22003)", *u.MinThreshold, err)
		}
	}
	after, err := repo.Get(ctx, q.ID)
	if err != nil {
		t.Fatalf("Get : %v", err)
	}
	assertSameProduct(t, "après modifications refusées", after, got)
}
