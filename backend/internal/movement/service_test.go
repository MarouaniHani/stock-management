package movement

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// Le service :
//   - valide les champs (400 = ErrInvalidInput) AVANT tout appel au dépôt ;
//   - renvoie ErrProductNotFound pour un productId nul ou négatif ;
//   - remplit Date avec l'horloge injectée si elle est absente ;
//   - refuse une date postérieure de plus de 5 minutes à l'horloge ;
//   - retire les espaces Unicode autour du commentaire (vide = absent) ;
//   - trie les listes et calcule BelowThreshold.

func newTestService(repo Repository) *Service {
	return NewService(repo, fixedClock)
}

// stockOf construit un dépôt avec un produit dont le stock vaut qty.
func stockOf(qty int64) (*fakeRepository, int64) {
	repo := newFakeRepository()
	id := repo.addProduct("VIS-1", "Vis", "pièce", 0)
	if qty > 0 {
		repo.seedMovement(id, TypeIn, qty, fixedNow.Add(-48*time.Hour), "")
	}
	return repo, id
}

func TestService_Create(t *testing.T) {
	past := time.Date(2020, 3, 4, 5, 6, 7, 0, time.UTC)
	paris := time.FixedZone("UTC+2", 2*3600)

	tests := []struct {
		name    string
		stock   int64 // stock initial du produit existant
		input   func(pid int64) NewMovement
		wantErr error
		// vérifications complémentaires en cas de succès
		wantDate    *time.Time
		wantComment string
	}{
		{
			name:     "entrée valide sans date : date = maintenant (horloge injectée)",
			input:    func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 5} },
			wantDate: timePtr(fixedNow),
		},
		{
			name: "entrée avec date passée",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 5, Date: timePtr(past)}
			},
			wantDate: timePtr(past),
		},
		{
			name: "date avec fuseau conservée comme instant",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Date: timePtr(time.Date(2026, 6, 1, 13, 0, 0, 0, paris))}
			},
			wantDate: timePtr(time.Date(2026, 6, 1, 11, 0, 0, 0, time.UTC)),
		},
		{
			name: "date dans 4 min 59 s : acceptée (tolérance)",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Date: timePtr(fixedNow.Add(4*time.Minute + 59*time.Second))}
			},
			wantDate: timePtr(fixedNow.Add(4*time.Minute + 59*time.Second)),
		},
		{
			name: "date dans exactement 5 min : acceptée",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Date: timePtr(fixedNow.Add(5 * time.Minute))}
			},
			wantDate: timePtr(fixedNow.Add(5 * time.Minute)),
		},
		{
			name: "date dans 5 min 1 s : refusée",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Date: timePtr(fixedNow.Add(5*time.Minute + time.Second))}
			},
			wantErr: ErrInvalidInput,
		},
		{
			name: "date dans un an : refusée",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Date: timePtr(fixedNow.AddDate(1, 0, 0))}
			},
			wantErr: ErrInvalidInput,
		},
		{
			name:  "quantité maximale 1 000 000 000",
			input: func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1_000_000_000} },
		},
		{name: "quantité 0", input: func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 0} }, wantErr: ErrInvalidInput},
		{name: "quantité négative", input: func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: TypeIn, Quantity: -3} }, wantErr: ErrInvalidInput},
		{name: "quantité au-delà du maximum", input: func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1_000_000_001} }, wantErr: ErrInvalidInput},
		{name: "type vide", input: func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: "", Quantity: 1} }, wantErr: ErrInvalidInput},
		{name: "type en majuscules", input: func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: "IN", Quantity: 1} }, wantErr: ErrInvalidInput},
		{name: "type inconnu", input: func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: "transfer", Quantity: 1} }, wantErr: ErrInvalidInput},

		// commentaire
		{
			name: "commentaire : espaces Unicode retirés autour",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Comment: " \t Livraison  n°42\n　 "}
			},
			wantComment: "Livraison  n°42",
		},
		{
			name: "commentaire uniquement d'espaces : absent",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Comment: " \t\n  "}
			},
			wantComment: "",
		},
		{
			name: "commentaire de 500 caractères (multi-octets) accepté",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Comment: strings.Repeat("é", 500)}
			},
			wantComment: strings.Repeat("é", 500),
		},
		{
			name: "commentaire de 500 caractères après retrait des espaces accepté",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Comment: "   " + strings.Repeat("c", 500) + "   "}
			},
			wantComment: strings.Repeat("c", 500),
		},
		{
			name: "commentaire de 501 caractères refusé",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Comment: strings.Repeat("é", 501)}
			},
			wantErr: ErrInvalidInput,
		},

		// produit inexistant (404)
		{name: "produit inexistant", input: func(pid int64) NewMovement { return NewMovement{ProductID: pid + 999, Type: TypeIn, Quantity: 1} }, wantErr: ErrProductNotFound},
		{name: "productId nul", input: func(pid int64) NewMovement { return NewMovement{ProductID: 0, Type: TypeIn, Quantity: 1} }, wantErr: ErrProductNotFound},
		{name: "productId négatif", input: func(pid int64) NewMovement { return NewMovement{ProductID: -7, Type: TypeIn, Quantity: 1} }, wantErr: ErrProductNotFound},

		// ordre des contrôles
		{
			name:    "400 avant 404 : produit inexistant et quantité invalide",
			input:   func(pid int64) NewMovement { return NewMovement{ProductID: pid + 999, Type: TypeIn, Quantity: 0} },
			wantErr: ErrInvalidInput,
		},
		{
			name:    "400 avant 404 : productId nul et type invalide",
			input:   func(pid int64) NewMovement { return NewMovement{ProductID: 0, Type: "x", Quantity: 1} },
			wantErr: ErrInvalidInput,
		},
		{
			name: "400 avant 404 : productId négatif et date trop future",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: -1, Type: TypeIn, Quantity: 1, Date: timePtr(fixedNow.Add(time.Hour))}
			},
			wantErr: ErrInvalidInput,
		},
		{
			name:    "404 avant 409 : sortie sur produit inexistant",
			input:   func(pid int64) NewMovement { return NewMovement{ProductID: pid + 999, Type: TypeOut, Quantity: 5} },
			wantErr: ErrProductNotFound,
		},
		{
			name: "400 avant 409 : sortie excessive avec commentaire trop long",
			input: func(pid int64) NewMovement {
				return NewMovement{ProductID: pid, Type: TypeOut, Quantity: 5, Comment: strings.Repeat("x", 501)}
			},
			wantErr: ErrInvalidInput,
		},

		// stock (409)
		{name: "sortie sans stock", stock: 0, input: func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: TypeOut, Quantity: 1} }, wantErr: ErrInsufficientStock},
		{name: "sortie supérieure au stock", stock: 5, input: func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: TypeOut, Quantity: 6} }, wantErr: ErrInsufficientStock},
		{name: "sortie égale au stock", stock: 5, input: func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: TypeOut, Quantity: 5} }},
		{name: "sortie inférieure au stock", stock: 5, input: func(pid int64) NewMovement { return NewMovement{ProductID: pid, Type: TypeOut, Quantity: 2} }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, pid := stockOf(tt.stock)
			svc := newTestService(repo)
			in := tt.input(pid)

			got, err := svc.Create(context.Background(), in)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Create(%+v) : erreur = %v, attendu %v", in, err, tt.wantErr)
				}
				if errors.Is(tt.wantErr, ErrInvalidInput) && repo.createCalls != 0 {
					t.Errorf("une entrée invalide ne doit pas atteindre le dépôt (createCalls = %d)", repo.createCalls)
				}
				return
			}
			if err != nil {
				t.Fatalf("Create(%+v) : erreur inattendue %v", in, err)
			}
			if got.ID <= 0 {
				t.Errorf("ID = %d, attendu > 0", got.ID)
			}
			if got.ProductID != in.ProductID || got.Type != in.Type || got.Quantity != in.Quantity {
				t.Errorf("mouvement = %+v, attendu productId=%d type=%s quantity=%d", got, in.ProductID, in.Type, in.Quantity)
			}
			if repo.lastCreate.Date == nil {
				t.Fatal("le dépôt doit recevoir une Date non nil (remplie par le service si absente)")
			}
			if tt.wantDate != nil {
				if !repo.lastCreate.Date.Equal(*tt.wantDate) {
					t.Errorf("Date transmise au dépôt = %v, attendu %v", *repo.lastCreate.Date, *tt.wantDate)
				}
				if !got.Date.Equal(*tt.wantDate) {
					t.Errorf("Date renvoyée = %v, attendu %v", got.Date, *tt.wantDate)
				}
			}
			if repo.lastCreate.Comment != tt.wantComment {
				t.Errorf("Comment transmis au dépôt = %q, attendu %q", repo.lastCreate.Comment, tt.wantComment)
			}
			if got.Comment != tt.wantComment {
				t.Errorf("Comment renvoyé = %q, attendu %q", got.Comment, tt.wantComment)
			}
		})
	}
}

// Le contrôle de stock porte sur le stock TOTAL, toutes dates confondues.
func TestService_Create_StockCheckIgnoresDates(t *testing.T) {
	repo := newFakeRepository()
	pid := repo.addProduct("A", "A", "pièce", 0)
	svc := newTestService(repo)
	ctx := context.Background()

	// Entrée de 10 le 10 janvier.
	if _, err := svc.Create(ctx, NewMovement{ProductID: pid, Type: TypeIn, Quantity: 10, Date: timePtr(time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC))}); err != nil {
		t.Fatalf("entrée : %v", err)
	}
	// Sortie de 10 datée AVANT l'entrée : acceptée (le stock total vaut 10).
	if _, err := svc.Create(ctx, NewMovement{ProductID: pid, Type: TypeOut, Quantity: 10, Date: timePtr(time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC))}); err != nil {
		t.Fatalf("sortie antérieure à l'entrée : erreur = %v, attendu succès (contrôle sur le stock total)", err)
	}
	// Plus rien en stock : une sortie de 1 est refusée.
	if _, err := svc.Create(ctx, NewMovement{ProductID: pid, Type: TypeOut, Quantity: 1}); !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("sortie sur stock nul : erreur = %v, attendu ErrInsufficientStock", err)
	}
}

func TestService_Create_RepositoryError(t *testing.T) {
	repo, pid := stockOf(0)
	repo.failWith = errors.New("panne de base")
	svc := newTestService(repo)

	_, err := svc.Create(context.Background(), NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1})
	if err == nil || errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrProductNotFound) || errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("erreur = %v, attendu l'erreur technique du dépôt", err)
	}
}

func TestService_List(t *testing.T) {
	d1 := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 2, 1, 8, 0, 0, 0, time.UTC)
	d3 := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)

	newRepo := func() (*fakeRepository, int64, int64, map[string]int64) {
		repo := newFakeRepository()
		a := repo.addProduct("A", "A", "pièce", 0)
		b := repo.addProduct("B", "B", "pièce", 0)
		ids := map[string]int64{}
		// Insertion volontairement dans le désordre.
		ids["a-d2"] = repo.seedMovement(a, TypeIn, 5, d2, "").ID
		ids["b-d3"] = repo.seedMovement(b, TypeIn, 7, d3, "").ID
		ids["a-d1"] = repo.seedMovement(a, TypeIn, 3, d1, "").ID
		ids["a-d2-bis"] = repo.seedMovement(a, TypeOut, 1, d2, "").ID // même date que a-d2, id plus grand
		return repo, a, b, ids
	}

	tests := []struct {
		name      string
		productID func(a, b int64) *int64
		want      []string // clés de ids, dans l'ordre attendu
	}{
		{
			name:      "tous, date décroissante puis id décroissant",
			productID: func(a, b int64) *int64 { return nil },
			want:      []string{"b-d3", "a-d2-bis", "a-d2", "a-d1"},
		},
		{
			name:      "filtré sur un produit",
			productID: func(a, b int64) *int64 { return int64Ptr(a) },
			want:      []string{"a-d2-bis", "a-d2", "a-d1"},
		},
		{
			name:      "produit inexistant : liste vide",
			productID: func(a, b int64) *int64 { return int64Ptr(b + 100) },
			want:      []string{},
		},
		{
			name:      "productId nul : liste vide",
			productID: func(a, b int64) *int64 { return int64Ptr(0) },
			want:      []string{},
		},
		{
			name:      "productId négatif : liste vide",
			productID: func(a, b int64) *int64 { return int64Ptr(-1) },
			want:      []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, a, b, ids := newRepo()
			svc := newTestService(repo)

			got, err := svc.List(context.Background(), tt.productID(a, b))
			if err != nil {
				t.Fatalf("List : erreur inattendue %v", err)
			}
			if got == nil {
				t.Fatal("List = nil, attendu une slice non nil (encodée [] en JSON)")
			}
			if len(got) != len(tt.want) {
				t.Fatalf("len(List) = %d, attendu %d : %+v", len(got), len(tt.want), got)
			}
			for i, key := range tt.want {
				if got[i].ID != ids[key] {
					t.Errorf("List[%d].ID = %d, attendu %d (%s)", i, got[i].ID, ids[key], key)
				}
			}
		})
	}

	t.Run("erreur du dépôt", func(t *testing.T) {
		repo := newFakeRepository()
		repo.failWith = errors.New("panne")
		if _, err := newTestService(repo).List(context.Background(), nil); err == nil {
			t.Fatal("erreur attendue")
		}
	})
}

func TestService_StockAndAlerts(t *testing.T) {
	type prod struct {
		sku       string
		threshold int
		ins, outs []int64
	}
	type row struct {
		sku   string
		qty   int64
		below bool
	}
	tests := []struct {
		name       string
		products   []prod
		wantStock  []row
		wantAlerts []string
	}{
		{
			name:       "aucun produit",
			wantStock:  []row{},
			wantAlerts: []string{},
		},
		{
			name: "produit sans mouvement : quantité 0",
			products: []prod{
				{sku: "SANS-MVT", threshold: 3},
			},
			wantStock:  []row{{"SANS-MVT", 0, true}},
			wantAlerts: []string{"SANS-MVT"},
		},
		{
			name: "seuil 0 : jamais d'alerte, même à quantité 0",
			products: []prod{
				{sku: "ZERO", threshold: 0},
				{sku: "ZERO-STOCK", threshold: 0, ins: []int64{4}, outs: []int64{4}},
			},
			wantStock:  []row{{"ZERO", 0, false}, {"ZERO-STOCK", 0, false}},
			wantAlerts: []string{},
		},
		{
			name: "quantité = entrées - sorties ; alerte si quantité <= seuil",
			products: []prod{
				{sku: "EGAL", threshold: 5, ins: []int64{10, 2}, outs: []int64{4, 3}},   // 5 <= 5
				{sku: "DESSUS", threshold: 5, ins: []int64{10}, outs: []int64{4}},       // 6 > 5
				{sku: "DESSOUS", threshold: 5, ins: []int64{3}},                         // 3 <= 5
				{sku: "GROS", threshold: 1, ins: []int64{1_000_000_000, 1_000_000_000}}, // dépasse int32
			},
			wantStock: []row{
				{"DESSOUS", 3, true},
				{"DESSUS", 6, false},
				{"EGAL", 5, true},
				{"GROS", 2_000_000_000, false},
			},
			wantAlerts: []string{"DESSOUS", "EGAL"},
		},
		{
			name: "tri par SKU sans tenir compte de la casse",
			// Un tri sensible à la casse donnerait AB, B-1, C, abc.
			products: []prod{
				{sku: "C", threshold: 10},
				{sku: "abc", threshold: 10},
				{sku: "B-1", threshold: 10},
				{sku: "AB", threshold: 10},
			},
			wantStock:  []row{{"AB", 0, true}, {"abc", 0, true}, {"B-1", 0, true}, {"C", 0, true}},
			wantAlerts: []string{"AB", "abc", "B-1", "C"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			ids := map[string]int64{}
			for _, p := range tt.products {
				id := repo.addProduct(p.sku, "Nom "+p.sku, "pièce", p.threshold)
				ids[p.sku] = id
				for _, q := range p.ins {
					repo.seedMovement(id, TypeIn, q, fixedNow.Add(-time.Hour), "")
				}
				for _, q := range p.outs {
					repo.seedMovement(id, TypeOut, q, fixedNow.Add(-time.Minute), "")
				}
			}
			svc := newTestService(repo)
			ctx := context.Background()

			stock, err := svc.Stock(ctx)
			if err != nil {
				t.Fatalf("Stock : erreur inattendue %v", err)
			}
			if stock == nil {
				t.Fatal("Stock = nil, attendu une slice non nil")
			}
			if len(stock) != len(tt.wantStock) {
				t.Fatalf("len(Stock) = %d, attendu %d : %+v", len(stock), len(tt.wantStock), stock)
			}
			for i, w := range tt.wantStock {
				g := stock[i]
				if g.SKU != w.sku || g.Quantity != w.qty || g.BelowThreshold != w.below {
					t.Errorf("Stock[%d] = {SKU:%q Quantity:%d BelowThreshold:%v}, attendu {%q %d %v}",
						i, g.SKU, g.Quantity, g.BelowThreshold, w.sku, w.qty, w.below)
				}
				if g.ProductID != ids[w.sku] || g.Name != "Nom "+w.sku || g.Unit != "pièce" {
					t.Errorf("Stock[%d] champs produit incorrects : %+v", i, g)
				}
			}

			alerts, err := svc.Alerts(ctx)
			if err != nil {
				t.Fatalf("Alerts : erreur inattendue %v", err)
			}
			if alerts == nil {
				t.Fatal("Alerts = nil, attendu une slice non nil")
			}
			if len(alerts) != len(tt.wantAlerts) {
				t.Fatalf("len(Alerts) = %d, attendu %d : %+v", len(alerts), len(tt.wantAlerts), alerts)
			}
			for i, sku := range tt.wantAlerts {
				if alerts[i].SKU != sku {
					t.Errorf("Alerts[%d].SKU = %q, attendu %q", i, alerts[i].SKU, sku)
				}
				if !alerts[i].BelowThreshold {
					t.Errorf("Alerts[%d].BelowThreshold = false, attendu true", i)
				}
			}
		})
	}

	t.Run("erreur du dépôt", func(t *testing.T) {
		repo := newFakeRepository()
		repo.failWith = errors.New("panne")
		svc := newTestService(repo)
		if _, err := svc.Stock(context.Background()); err == nil {
			t.Error("Stock : erreur attendue")
		}
		if _, err := svc.Alerts(context.Background()); err == nil {
			t.Error("Alerts : erreur attendue")
		}
	})
}

// Sans horloge fournie (nil), le service utilise l'heure réelle.
func TestNewService_NilClockUsesRealTime(t *testing.T) {
	repo, pid := stockOf(0)
	svc := NewService(repo, nil)
	before := time.Now().Add(-time.Second)

	m, err := svc.Create(context.Background(), NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1})
	if err != nil {
		t.Fatalf("Create : %v", err)
	}
	if m.Date.Before(before) || m.Date.After(time.Now().Add(time.Second)) {
		t.Errorf("Date = %v, attendu l'heure actuelle", m.Date)
	}
	// Une date à +10 min de l'heure réelle est refusée.
	_, err = svc.Create(context.Background(), NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Date: timePtr(time.Now().Add(10 * time.Minute))})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("date à +10 min : erreur = %v, attendu ErrInvalidInput", err)
	}
}

// ---------- borne inférieure de la date (contrat : < 1900-01-01T00:00:00Z => 400) ----------

// mustRFC3339 analyse une date RFC 3339 (avec fuseau) ou fait échouer le test.
func mustRFC3339(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("date de test %q invalide : %v", s, err)
	}
	return d
}

// Une date antérieure au 1900-01-01T00:00:00Z, comparée en UTC après prise en
// compte du fuseau, est refusée (ErrInvalidInput) sans appel au dépôt.
func TestService_Create_DateLowerBound(t *testing.T) {
	tests := []struct {
		name    string
		date    string
		wantErr error
		wantUTC string // instant attendu (UTC) en cas de succès
	}{
		{name: "année 0 avec fuseau +01:00 (année -1 en UTC)", date: "0000-01-01T00:00:00+01:00", wantErr: ErrInvalidInput},
		{name: "an 1", date: "0001-01-01T00:00:00Z", wantErr: ErrInvalidInput},
		{name: "une microseconde avant 1900", date: "1899-12-31T23:59:59.999999Z", wantErr: ErrInvalidInput},
		{name: "1900-01-01T00:30+01:00 = 1899-12-31T23:30Z", date: "1900-01-01T00:30:00+01:00", wantErr: ErrInvalidInput},
		{name: "exactement 1900-01-01T00:00:00Z", date: "1900-01-01T00:00:00Z", wantUTC: "1900-01-01T00:00:00Z"},
		{name: "1899-12-31T23:00-01:00 = 1900-01-01T00:00Z", date: "1899-12-31T23:00:00-01:00", wantUTC: "1900-01-01T00:00:00Z"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			pid := repo.addProduct("VIS-1", "Vis", "pièce", 0)
			svc := newTestService(repo)
			d := mustRFC3339(t, tt.date)

			got, err := svc.Create(context.Background(), NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Date: &d})

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Create(date=%s) : erreur = %v, attendu %v", tt.date, err, tt.wantErr)
				}
				if repo.createCalls != 0 {
					t.Errorf("une date hors bornes ne doit pas atteindre le dépôt (createCalls = %d)", repo.createCalls)
				}
				return
			}
			if err != nil {
				t.Fatalf("Create(date=%s) : erreur inattendue %v", tt.date, err)
			}
			want := mustRFC3339(t, tt.wantUTC)
			if !got.Date.Equal(want) {
				t.Errorf("Date = %v, attendu %v", got.Date, want)
			}
			if repo.lastCreate.Date == nil || !repo.lastCreate.Date.Equal(want) {
				t.Errorf("Date transmise au dépôt = %v, attendu %v", repo.lastCreate.Date, want)
			}
		})
	}
}

// ---------- caractère U+0000 (NUL) dans le commentaire => 400 ----------

func TestService_Create_CommentWithNUL(t *testing.T) {
	tests := []struct {
		name    string
		comment string
	}{
		{"NUL au milieu", "a\u0000b"},
		{"NUL seul", "\u0000"},
		{"NUL entouré d'espaces", "  \u0000  "},
		{"NUL entouré d'espacements Unicode", "\t\n\u0000\r\n "},
		{"NUL en fin de texte", "Livraison\u0000"},
		{"NUL en début de texte", "\u0000Livraison"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			pid := repo.addProduct("VIS-1", "Vis", "pièce", 0)
			svc := newTestService(repo)

			_, err := svc.Create(context.Background(), NewMovement{ProductID: pid, Type: TypeIn, Quantity: 1, Comment: tt.comment})

			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("Create(comment=%q) : erreur = %v, attendu ErrInvalidInput", tt.comment, err)
			}
			if repo.createCalls != 0 {
				t.Errorf("un commentaire contenant U+0000 ne doit pas atteindre le dépôt (createCalls = %d)", repo.createCalls)
			}
		})
	}
}
