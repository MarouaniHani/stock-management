package product

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// Le service retire les espaces au début et à la fin de SKU, Name et Unit AVANT
// validation et AVANT d'appeler le dépôt (le dépôt reçoit des valeurs nettoyées).
func TestService_Create(t *testing.T) {
	tests := []struct {
		name          string
		input         NewProduct
		wantErr       error
		wantThreshold int
		// valeurs attendues après retrait des espaces ; vides = identiques à l'entrée
		wantSKU, wantName, wantUnit string
	}{
		{
			name:          "produit valide avec seuil",
			input:         NewProduct{SKU: "VIS-001", Name: "Vis à bois 4x40", Unit: "pièce", MinThreshold: 100},
			wantThreshold: 100,
		},
		{
			name:          "seuil absent vaut 0",
			input:         NewProduct{SKU: "VIS-002", Name: "Vis", Unit: "pièce"},
			wantThreshold: 0,
		},
		{
			name:  "longueurs maximales acceptées (comptées en caractères)",
			input: NewProduct{SKU: strings.Repeat("S", 50), Name: strings.Repeat("é", 200), Unit: strings.Repeat("è", 20)},
		},
		{name: "SKU vide", input: NewProduct{SKU: "", Name: "Vis", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "SKU trop long", input: NewProduct{SKU: strings.Repeat("S", 51), Name: "Vis", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "nom vide", input: NewProduct{SKU: "VIS-003", Name: "", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "nom trop long", input: NewProduct{SKU: "VIS-003", Name: strings.Repeat("n", 201), Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "unité vide", input: NewProduct{SKU: "VIS-003", Name: "Vis", Unit: ""}, wantErr: ErrInvalidInput},
		{name: "unité trop longue", input: NewProduct{SKU: "VIS-003", Name: "Vis", Unit: strings.Repeat("u", 21)}, wantErr: ErrInvalidInput},
		{name: "seuil négatif", input: NewProduct{SKU: "VIS-003", Name: "Vis", Unit: "pièce", MinThreshold: -1}, wantErr: ErrInvalidInput},

		// retrait des espaces
		{
			name:     "espaces retirés autour de sku, nom et unité",
			input:    NewProduct{SKU: "  ABC-1  ", Name: "  Vis à bois  ", Unit: "  pièce  "},
			wantSKU:  "ABC-1",
			wantName: "Vis à bois",
			wantUnit: "pièce",
		},
		{
			name:     "espaces intérieurs conservés",
			input:    NewProduct{SKU: " A B ", Name: " Vis  à  bois ", Unit: " m 2 "},
			wantSKU:  "A B",
			wantName: "Vis  à  bois",
			wantUnit: "m 2",
		},
		{
			name:     "longueurs maximales mesurées après retrait des espaces",
			input:    NewProduct{SKU: "  " + strings.Repeat("S", 50) + "  ", Name: " " + strings.Repeat("é", 200) + " ", Unit: "   " + strings.Repeat("è", 20) + "   "},
			wantSKU:  strings.Repeat("S", 50),
			wantName: strings.Repeat("é", 200),
			wantUnit: strings.Repeat("è", 20),
		},
		{name: "SKU fait uniquement d'espaces", input: NewProduct{SKU: "   ", Name: "Vis", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "nom fait uniquement d'espaces", input: NewProduct{SKU: "VIS-003", Name: "   ", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "unité faite uniquement d'espaces", input: NewProduct{SKU: "VIS-003", Name: "Vis", Unit: "   "}, wantErr: ErrInvalidInput},
		{name: "SKU trop long après retrait (51)", input: NewProduct{SKU: " " + strings.Repeat("S", 51) + " ", Name: "Vis", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "nom trop long après retrait (201)", input: NewProduct{SKU: "VIS-003", Name: " " + strings.Repeat("n", 201) + " ", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "unité trop longue après retrait (21)", input: NewProduct{SKU: "VIS-003", Name: "Vis", Unit: " " + strings.Repeat("u", 21) + " "}, wantErr: ErrInvalidInput},

		// retrait de tous les espacements Unicode (unicode.IsSpace), pas seulement l'espace
		{
			name:     "tabulation, retours à la ligne et espace insécable retirés",
			input:    NewProduct{SKU: "\tABC-1\n", Name: " Vis à bois\r\n", Unit: "\r\n\tpièce "},
			wantSKU:  "ABC-1",
			wantName: "Vis à bois",
			wantUnit: "pièce",
		},
		{
			name:     "autres espacements Unicode retirés (\\v, \\f, U+0085, U+2003, U+202F, U+3000)",
			input:    NewProduct{SKU: "\v\fABC-2\u0085", Name: " Vis　", Unit: " pièce "},
			wantSKU:  "ABC-2",
			wantName: "Vis",
			wantUnit: "pièce",
		},
		{
			name:     "espacements Unicode intérieurs conservés",
			input:    NewProduct{SKU: "\tA B\n", Name: "\r\nVis\tà\nbois ", Unit: " m 2\t"},
			wantSKU:  "A B",
			wantName: "Vis\tà\nbois",
			wantUnit: "m 2",
		},
		{
			name: "longueurs maximales mesurées après retrait des espacements Unicode",
			input: NewProduct{
				SKU:  "\t" + strings.Repeat("S", 50) + "\n",
				Name: " " + strings.Repeat("é", 200) + "\r\n",
				Unit: "\r\n" + strings.Repeat("è", 20) + " \t",
			},
			wantSKU:  strings.Repeat("S", 50),
			wantName: strings.Repeat("é", 200),
			wantUnit: strings.Repeat("è", 20),
		},
		{name: "SKU fait uniquement d'espacements Unicode", input: NewProduct{SKU: "\t\n\r\n ", Name: "Vis", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "nom fait uniquement d'espacements Unicode", input: NewProduct{SKU: "VIS-003", Name: " \t\r\n", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "unité faite uniquement d'espacements Unicode", input: NewProduct{SKU: "VIS-003", Name: "Vis", Unit: "\r\n \t"}, wantErr: ErrInvalidInput},
		{name: "SKU fait uniquement de U+2003 et U+3000", input: NewProduct{SKU: " 　", Name: "Vis", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "SKU trop long après retrait Unicode (51)", input: NewProduct{SKU: "\t" + strings.Repeat("S", 51) + "\n", Name: "Vis", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "nom trop long après retrait Unicode (201)", input: NewProduct{SKU: "VIS-003", Name: " " + strings.Repeat("n", 201) + "\r\n", Unit: "pièce"}, wantErr: ErrInvalidInput},
		{name: "unité trop longue après retrait Unicode (21)", input: NewProduct{SKU: "VIS-003", Name: "Vis", Unit: "\t" + strings.Repeat("u", 21) + " "}, wantErr: ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			svc := NewService(repo)
			wantSKU, wantName, wantUnit := tt.input.SKU, tt.input.Name, tt.input.Unit
			if tt.wantSKU != "" {
				wantSKU = tt.wantSKU
			}
			if tt.wantName != "" {
				wantName = tt.wantName
			}
			if tt.wantUnit != "" {
				wantUnit = tt.wantUnit
			}

			got, err := svc.Create(context.Background(), tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("erreur = %v, attendu %v", err, tt.wantErr)
				}
				if repo.createCalls != 0 {
					t.Errorf("le dépôt ne doit pas être appelé pour une entrée invalide (appels = %d)", repo.createCalls)
				}
				return
			}
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if got.ID == 0 {
				t.Errorf("ID non attribué")
			}
			if got.SKU != wantSKU || got.Name != wantName || got.Unit != wantUnit {
				t.Errorf("produit renvoyé = %+v, attendu sku=%q name=%q unit=%q", got, wantSKU, wantName, wantUnit)
			}
			if len(repo.products) != 1 {
				t.Fatalf("%d produits en dépôt, attendu 1", len(repo.products))
			}
			if s := repo.products[0]; s.SKU != wantSKU || s.Name != wantName || s.Unit != wantUnit {
				t.Errorf("produit enregistré = %+v, attendu sku=%q name=%q unit=%q", s, wantSKU, wantName, wantUnit)
			}
			if got.MinThreshold != tt.wantThreshold {
				t.Errorf("minThreshold = %d, attendu %d", got.MinThreshold, tt.wantThreshold)
			}
			if got.CreatedAt.IsZero() {
				t.Errorf("createdAt non renseigné")
			}
		})
	}
}

// L'unicité du SKU ne tient pas compte de la casse ; la comparaison se fait
// après retrait des espaces.
func TestService_Create_DuplicateSKU(t *testing.T) {
	tests := []struct {
		name     string
		existing string
		sku      string
	}{
		{"même SKU", "VIS-001", "VIS-001"},
		{"minuscules puis majuscules", "abc", "ABC"},
		{"majuscules puis minuscules", "ABC", "abc"},
		{"casse mélangée", "Vis-001", "vIS-001"},
		{"espaces et casse différente", "abc", "  ABC  "},
		{"tabulation, retour à la ligne et casse différente", "abc", "\tABC\n"},
		{"espace insécable, CRLF et casse différente", "ABC", " abc\r\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			existing := repo.seed(tt.existing, "Vis", "pièce", 0)
			svc := NewService(repo)

			_, err := svc.Create(context.Background(), NewProduct{SKU: tt.sku, Name: "Autre", Unit: "pièce"})
			if !errors.Is(err, ErrDuplicateSKU) {
				t.Fatalf("erreur = %v, attendu ErrDuplicateSKU", err)
			}
			if len(repo.products) != 1 || repo.products[0] != existing {
				t.Errorf("le dépôt ne doit pas être modifié : %+v", repo.products)
			}
		})
	}
}

// Le SKU est enregistré avec la casse envoyée (après retrait des espaces).
func TestService_Create_PreservesSKUCase(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	got, err := svc.Create(context.Background(), NewProduct{SKU: " AbC-1x ", Name: "Vis", Unit: "pièce"})
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	if got.SKU != "AbC-1x" {
		t.Errorf("sku renvoyé = %q, attendu %q", got.SKU, "AbC-1x")
	}
	if len(repo.products) != 1 {
		t.Fatalf("%d produits en dépôt, attendu 1", len(repo.products))
	}
	if repo.products[0].SKU != "AbC-1x" {
		t.Errorf("sku enregistré = %q, attendu %q", repo.products[0].SKU, "AbC-1x")
	}
}

// Deux SKU différents (hors casse) restent autorisés.
func TestService_Create_DifferentSKUsAllowed(t *testing.T) {
	repo := newFakeRepository()
	repo.seed("abc", "Vis", "pièce", 0)
	svc := NewService(repo)

	if _, err := svc.Create(context.Background(), NewProduct{SKU: "ABD", Name: "Vis", Unit: "pièce"}); err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	if len(repo.products) != 2 {
		t.Errorf("%d produits, attendu 2", len(repo.products))
	}
}

func TestService_List_SortedBySKU(t *testing.T) {
	repo := newFakeRepository()
	repo.seed("C-300", "C", "pièce", 0)
	repo.seed("A-100", "A", "pièce", 0)
	repo.seed("B-200", "B", "kg", 5)
	svc := NewService(repo)

	got, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	want := []string{"A-100", "B-200", "C-300"}
	if len(got) != len(want) {
		t.Fatalf("%d produits, attendu %d", len(got), len(want))
	}
	for i, sku := range want {
		if got[i].SKU != sku {
			t.Errorf("produit[%d].SKU = %q, attendu %q", i, got[i].SKU, sku)
		}
	}
}

// Le tri par SKU ne tient pas compte de la casse : "abc" se place après "AB"
// et avant "B-1" (un tri sensible à la casse donnerait "AB", "B-1", "abc").
func TestService_List_SortedBySKU_CaseInsensitive(t *testing.T) {
	tests := []struct {
		name   string
		seeded []string
		want   []string
	}{
		{
			name:   "minuscules et majuscules mêlées",
			seeded: []string{"B-1", "abc", "AB"},
			want:   []string{"AB", "abc", "B-1"},
		},
		{
			name:   "autre ordre d'insertion",
			seeded: []string{"abc", "B-1", "AB"},
			want:   []string{"AB", "abc", "B-1"},
		},
		{
			name:   "minuscules intercalées entre majuscules",
			seeded: []string{"Z-9", "b-2", "a-1", "C-3"},
			want:   []string{"a-1", "b-2", "C-3", "Z-9"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			for _, sku := range tt.seeded {
				repo.seed(sku, "Produit "+sku, "pièce", 0)
			}
			svc := NewService(repo)

			got, err := svc.List(context.Background())
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("%d produits, attendu %d", len(got), len(tt.want))
			}
			for i, sku := range tt.want {
				if got[i].SKU != sku {
					t.Errorf("produit[%d].SKU = %q, attendu %q", i, got[i].SKU, sku)
				}
			}
		})
	}
}

func TestService_List_Empty(t *testing.T) {
	svc := NewService(newFakeRepository())
	got, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("%d produits, attendu 0", len(got))
	}
}

func TestService_Get(t *testing.T) {
	repo := newFakeRepository()
	p := repo.seed("VIS-001", "Vis", "pièce", 10)
	svc := NewService(repo)

	tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
		{name: "produit existant", id: p.ID},
		{name: "produit absent", id: 9999, wantErr: ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.Get(context.Background(), tt.id)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("erreur = %v, attendu %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if got != p {
				t.Errorf("produit = %+v, attendu %+v", got, p)
			}
		})
	}
}

func TestService_Update(t *testing.T) {
	tests := []struct {
		name      string
		missingID bool
		update    ProductUpdate
		wantErr   error
		check     func(t *testing.T, got Product)
	}{
		{
			name:   "modifier le nom seulement",
			update: ProductUpdate{Name: strPtr("Vis inox")},
			check: func(t *testing.T, got Product) {
				if got.Name != "Vis inox" || got.Unit != "pièce" || got.MinThreshold != 10 {
					t.Errorf("produit = %+v", got)
				}
			},
		},
		{
			name:   "modifier l'unité seulement",
			update: ProductUpdate{Unit: strPtr("boîte")},
			check: func(t *testing.T, got Product) {
				if got.Unit != "boîte" || got.Name != "Vis" {
					t.Errorf("produit = %+v", got)
				}
			},
		},
		{
			name:   "remettre le seuil à 0 (zéro distinct de absent)",
			update: ProductUpdate{MinThreshold: intPtr(0)},
			check: func(t *testing.T, got Product) {
				if got.MinThreshold != 0 {
					t.Errorf("minThreshold = %d, attendu 0", got.MinThreshold)
				}
			},
		},
		{
			name:   "tous les champs",
			update: ProductUpdate{Name: strPtr("N"), Unit: strPtr("kg"), MinThreshold: intPtr(3)},
			check: func(t *testing.T, got Product) {
				if got.Name != "N" || got.Unit != "kg" || got.MinThreshold != 3 || got.SKU != "VIS-001" {
					t.Errorf("produit = %+v", got)
				}
			},
		},
		{
			name:   "espaces retirés autour du nom et de l'unité",
			update: ProductUpdate{Name: strPtr("  Vis inox  "), Unit: strPtr("  boîte  ")},
			check: func(t *testing.T, got Product) {
				if got.Name != "Vis inox" || got.Unit != "boîte" {
					t.Errorf("produit = %+v, attendu name=%q unit=%q", got, "Vis inox", "boîte")
				}
			},
		},
		{
			name:   "longueurs maximales mesurées après retrait des espaces",
			update: ProductUpdate{Name: strPtr("  " + strings.Repeat("é", 200) + "  "), Unit: strPtr(" " + strings.Repeat("è", 20) + " ")},
			check: func(t *testing.T, got Product) {
				if got.Name != strings.Repeat("é", 200) || got.Unit != strings.Repeat("è", 20) {
					t.Errorf("produit = %+v", got)
				}
			},
		},
		{
			name:   "tabulation, retours à la ligne et espace insécable retirés",
			update: ProductUpdate{Name: strPtr("\tVis inox\r\n"), Unit: strPtr(" boîte\n")},
			check: func(t *testing.T, got Product) {
				if got.Name != "Vis inox" || got.Unit != "boîte" {
					t.Errorf("produit = %+v, attendu name=%q unit=%q", got, "Vis inox", "boîte")
				}
			},
		},
		{
			name:   "espacements Unicode intérieurs conservés",
			update: ProductUpdate{Name: strPtr(" Vis\tinox\n"), Unit: strPtr("\r\nm 2\t")},
			check: func(t *testing.T, got Product) {
				if got.Name != "Vis\tinox" || got.Unit != "m 2" {
					t.Errorf("produit = %+v, attendu name=%q unit=%q", got, "Vis\tinox", "m 2")
				}
			},
		},
		{
			name:   "longueurs maximales mesurées après retrait des espacements Unicode",
			update: ProductUpdate{Name: strPtr("\r\n" + strings.Repeat("é", 200) + " "), Unit: strPtr("\t" + strings.Repeat("è", 20) + "\n")},
			check: func(t *testing.T, got Product) {
				if got.Name != strings.Repeat("é", 200) || got.Unit != strings.Repeat("è", 20) {
					t.Errorf("produit = %+v", got)
				}
			},
		},
		{name: "nom fait uniquement d'espacements Unicode", update: ProductUpdate{Name: strPtr("\t\n\r\n ")}, wantErr: ErrInvalidInput},
		{name: "unité faite uniquement d'espacements Unicode", update: ProductUpdate{Unit: strPtr(" \r\n\t")}, wantErr: ErrInvalidInput},
		{name: "nom trop long après retrait Unicode (201)", update: ProductUpdate{Name: strPtr("\t" + strings.Repeat("n", 201) + " ")}, wantErr: ErrInvalidInput},
		{name: "unité trop longue après retrait Unicode (21)", update: ProductUpdate{Unit: strPtr("\r\n" + strings.Repeat("u", 21) + "\n")}, wantErr: ErrInvalidInput},
		{name: "nom fait uniquement d'espaces", update: ProductUpdate{Name: strPtr("   ")}, wantErr: ErrInvalidInput},
		{name: "unité faite uniquement d'espaces", update: ProductUpdate{Unit: strPtr("   ")}, wantErr: ErrInvalidInput},
		{name: "nom trop long après retrait (201)", update: ProductUpdate{Name: strPtr(" " + strings.Repeat("n", 201) + " ")}, wantErr: ErrInvalidInput},
		{name: "unité trop longue après retrait (21)", update: ProductUpdate{Unit: strPtr(" " + strings.Repeat("u", 21) + " ")}, wantErr: ErrInvalidInput},
		{name: "aucun champ", update: ProductUpdate{}, wantErr: ErrInvalidInput},
		{name: "nom vide", update: ProductUpdate{Name: strPtr("")}, wantErr: ErrInvalidInput},
		{name: "nom trop long", update: ProductUpdate{Name: strPtr(strings.Repeat("n", 201))}, wantErr: ErrInvalidInput},
		{name: "unité vide", update: ProductUpdate{Unit: strPtr("")}, wantErr: ErrInvalidInput},
		{name: "unité trop longue", update: ProductUpdate{Unit: strPtr(strings.Repeat("u", 21))}, wantErr: ErrInvalidInput},
		{name: "seuil négatif", update: ProductUpdate{MinThreshold: intPtr(-5)}, wantErr: ErrInvalidInput},
		{name: "produit absent", missingID: true, update: ProductUpdate{Name: strPtr("X")}, wantErr: ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			p := repo.seed("VIS-001", "Vis", "pièce", 10)
			svc := NewService(repo)
			id := p.ID
			if tt.missingID {
				id = 9999
			}

			got, err := svc.Update(context.Background(), id, tt.update)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("erreur = %v, attendu %v", err, tt.wantErr)
				}
				if errors.Is(tt.wantErr, ErrInvalidInput) {
					if repo.updateCalls != 0 {
						t.Errorf("le dépôt ne doit pas être appelé pour une entrée invalide")
					}
					if repo.products[0] != p {
						t.Errorf("le produit ne doit pas être modifié : %+v", repo.products[0])
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if got.ID != p.ID || got.SKU != p.SKU {
				t.Errorf("id/sku modifiés : %+v", got)
			}
			tt.check(t, got)
			// la version enregistrée correspond à la version renvoyée (valeurs nettoyées)
			if repo.products[0] != got {
				t.Errorf("produit enregistré = %+v, renvoyé = %+v", repo.products[0], got)
			}
		})
	}
}

func TestService_Delete(t *testing.T) {
	tests := []struct {
		name          string
		missingID     bool
		hasMovements  bool
		wantErr       error
		wantRemaining int
	}{
		{name: "suppression réussie", wantRemaining: 0},
		{name: "produit absent", missingID: true, wantErr: ErrNotFound, wantRemaining: 1},
		{name: "produit avec mouvements", hasMovements: true, wantErr: ErrHasMovements, wantRemaining: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			p := repo.seed("VIS-001", "Vis", "pièce", 0)
			if tt.hasMovements {
				repo.withMovements[p.ID] = true
			}
			svc := NewService(repo)
			id := p.ID
			if tt.missingID {
				id = 9999
			}

			err := svc.Delete(context.Background(), id)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("erreur = %v, attendu %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if len(repo.products) != tt.wantRemaining {
				t.Errorf("%d produits restants, attendu %d", len(repo.products), tt.wantRemaining)
			}
		})
	}
}

// Un id nul ou négatif ne désigne aucun produit : ErrNotFound, rien n'est modifié.
// Le plus grand int64 est un id valide mais inexistant.
func TestService_BoundaryIDs_NotFound(t *testing.T) {
	const maxInt64, minInt64 = int64(9223372036854775807), int64(-9223372036854775808)
	for _, id := range []int64{0, -1, minInt64, maxInt64} {
		t.Run(fmt.Sprint(id), func(t *testing.T) {
			repo := newFakeRepository()
			p := repo.seed("VIS-001", "Vis", "pièce", 10)
			svc := NewService(repo)
			ctx := context.Background()

			if _, err := svc.Get(ctx, id); !errors.Is(err, ErrNotFound) {
				t.Errorf("Get : erreur = %v, attendu ErrNotFound", err)
			}
			if _, err := svc.Update(ctx, id, ProductUpdate{Name: strPtr("X")}); !errors.Is(err, ErrNotFound) {
				t.Errorf("Update : erreur = %v, attendu ErrNotFound", err)
			}
			if err := svc.Delete(ctx, id); !errors.Is(err, ErrNotFound) {
				t.Errorf("Delete : erreur = %v, attendu ErrNotFound", err)
			}
			if len(repo.products) != 1 || repo.products[0] != p {
				t.Errorf("le dépôt ne doit pas être modifié : %+v", repo.products)
			}
		})
	}
}

func TestService_PropagatesRepositoryErrors(t *testing.T) {
	boom := errors.New("panne base")
	repo := newFakeRepository()
	repo.failWith = boom
	svc := NewService(repo)
	ctx := context.Background()

	if _, err := svc.List(ctx); !errors.Is(err, boom) {
		t.Errorf("List : erreur = %v, attendu %v", err, boom)
	}
	if _, err := svc.Get(ctx, 1); !errors.Is(err, boom) {
		t.Errorf("Get : erreur = %v, attendu %v", err, boom)
	}
	if _, err := svc.Create(ctx, NewProduct{SKU: "A", Name: "A", Unit: "u"}); !errors.Is(err, boom) {
		t.Errorf("Create : erreur = %v, attendu %v", err, boom)
	}
	if _, err := svc.Update(ctx, 1, ProductUpdate{Name: strPtr("A")}); !errors.Is(err, boom) {
		t.Errorf("Update : erreur = %v, attendu %v", err, boom)
	}
	if err := svc.Delete(ctx, 1); !errors.Is(err, boom) {
		t.Errorf("Delete : erreur = %v, attendu %v", err, boom)
	}
}

// ---------- caractère U+0000 (NUL) => ErrInvalidInput, sans appel au dépôt ----------

func TestService_Create_RejectsNUL(t *testing.T) {
	tests := []struct {
		name  string
		input NewProduct
	}{
		{"sku avec NUL au milieu", NewProduct{SKU: "VIS\u0000001", Name: "Vis", Unit: "pièce"}},
		{"sku NUL seul", NewProduct{SKU: "\u0000", Name: "Vis", Unit: "pièce"}},
		{"sku NUL entouré d'espaces", NewProduct{SKU: "  \u0000  ", Name: "Vis", Unit: "pièce"}},
		{"nom avec NUL au milieu", NewProduct{SKU: "VIS-001", Name: "Vis\u0000inox", Unit: "pièce"}},
		{"nom NUL seul", NewProduct{SKU: "VIS-001", Name: "\u0000", Unit: "pièce"}},
		{"nom NUL entouré d'espaces", NewProduct{SKU: "VIS-001", Name: "\t\u0000\n", Unit: "pièce"}},
		{"unité avec NUL à la fin", NewProduct{SKU: "VIS-001", Name: "Vis", Unit: "kg\u0000"}},
		{"unité NUL seul", NewProduct{SKU: "VIS-001", Name: "Vis", Unit: "\u0000"}},
		{"unité NUL entouré d'espaces", NewProduct{SKU: "VIS-001", Name: "Vis", Unit: " \u0000 "}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			svc := NewService(repo)

			_, err := svc.Create(context.Background(), tt.input)

			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Create(%+q) : erreur = %v, attendu ErrInvalidInput", []string{tt.input.SKU, tt.input.Name, tt.input.Unit}, err)
			}
			if repo.createCalls != 0 {
				t.Errorf("une valeur contenant U+0000 ne doit pas atteindre le dépôt (createCalls = %d)", repo.createCalls)
			}
		})
	}
}

func TestService_Update_RejectsNUL(t *testing.T) {
	tests := []struct {
		name  string
		input ProductUpdate
	}{
		{"nom avec NUL au milieu", ProductUpdate{Name: strPtr("Vis\u0000inox")}},
		{"nom NUL seul", ProductUpdate{Name: strPtr("\u0000")}},
		{"nom NUL entouré d'espaces", ProductUpdate{Name: strPtr("  \u0000  ")}},
		{"unité avec NUL", ProductUpdate{Unit: strPtr("k\u0000g")}},
		{"unité NUL seul", ProductUpdate{Unit: strPtr("\u0000")}},
		{"unité NUL entouré d'espaces", ProductUpdate{Unit: strPtr("\r\n\u0000 ")}},
		{"nom valide et unité avec NUL", ProductUpdate{Name: strPtr("Vis inox"), Unit: strPtr("kg\u0000"), MinThreshold: intPtr(3)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			p := repo.seed("VIS-001", "Vis", "pièce", 10)
			svc := NewService(repo)

			_, err := svc.Update(context.Background(), p.ID, tt.input)

			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Update : erreur = %v, attendu ErrInvalidInput", err)
			}
			if repo.updateCalls != 0 {
				t.Errorf("une valeur contenant U+0000 ne doit pas atteindre le dépôt (updateCalls = %d)", repo.updateCalls)
			}
		})
	}
}

// minThreshold est borné à 2147483647 (limite d'un int32, maximum du contrat).
// Au-delà : ErrInvalidInput, sans appel au dépôt (sinon PostgreSQL renverrait
// SQLSTATE 22003, soit un 500).
const maxThreshold = 2147483647

func TestService_Create_ThresholdUpperBound(t *testing.T) {
	tests := []struct {
		name      string
		threshold int
		wantErr   error
	}{
		{name: "2147483647 accepté (borne incluse)", threshold: maxThreshold},
		{name: "2147483648 refusé", threshold: maxThreshold + 1, wantErr: ErrInvalidInput},
		{name: "4294967296 refusé", threshold: 4294967296, wantErr: ErrInvalidInput},
		{name: "9223372036854775807 refusé", threshold: 9223372036854775807, wantErr: ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			svc := NewService(repo)

			got, err := svc.Create(context.Background(), NewProduct{SKU: "VIS-001", Name: "Vis", Unit: "pièce", MinThreshold: tt.threshold})

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("erreur = %v, attendu %v", err, tt.wantErr)
				}
				if repo.createCalls != 0 {
					t.Errorf("le dépôt ne doit pas être appelé pour un seuil hors borne (createCalls = %d)", repo.createCalls)
				}
				if len(repo.products) != 0 {
					t.Errorf("aucun produit ne doit être enregistré : %+v", repo.products)
				}
				return
			}
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if got.MinThreshold != tt.threshold {
				t.Errorf("minThreshold renvoyé = %d, attendu %d", got.MinThreshold, tt.threshold)
			}
			if len(repo.products) != 1 || repo.products[0].MinThreshold != tt.threshold {
				t.Errorf("produit enregistré = %+v, attendu minThreshold=%d", repo.products, tt.threshold)
			}
		})
	}
}

func TestService_Update_ThresholdUpperBound(t *testing.T) {
	tests := []struct {
		name    string
		update  ProductUpdate
		wantErr error
		want    int
	}{
		{name: "2147483647 accepté (borne incluse)", update: ProductUpdate{MinThreshold: intPtr(maxThreshold)}, want: maxThreshold},
		{name: "2147483648 refusé", update: ProductUpdate{MinThreshold: intPtr(maxThreshold + 1)}, wantErr: ErrInvalidInput},
		{name: "9223372036854775807 refusé", update: ProductUpdate{MinThreshold: intPtr(9223372036854775807)}, wantErr: ErrInvalidInput},
		{name: "nom valide et seuil 2147483648", update: ProductUpdate{Name: strPtr("Vis inox"), MinThreshold: intPtr(maxThreshold + 1)}, wantErr: ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			p := repo.seed("VIS-001", "Vis", "pièce", 10)
			svc := NewService(repo)

			got, err := svc.Update(context.Background(), p.ID, tt.update)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("erreur = %v, attendu %v", err, tt.wantErr)
				}
				if repo.updateCalls != 0 {
					t.Errorf("le dépôt ne doit pas être appelé pour un seuil hors borne (updateCalls = %d)", repo.updateCalls)
				}
				if repo.products[0] != p {
					t.Errorf("le produit ne doit pas être modifié : %+v", repo.products[0])
				}
				return
			}
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if got.MinThreshold != tt.want || repo.products[0].MinThreshold != tt.want {
				t.Errorf("minThreshold renvoyé = %d, enregistré = %d, attendu %d", got.MinThreshold, repo.products[0].MinThreshold, tt.want)
			}
		})
	}
}
