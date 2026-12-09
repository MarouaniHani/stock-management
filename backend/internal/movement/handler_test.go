package movement

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// ---------- utilitaires ----------

func newTestServer(repo Repository) http.Handler {
	mux := http.NewServeMux()
	NewHandler(NewService(repo, fixedClock)).RegisterRoutes(mux)
	return mux
}

func doRequest(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func assertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("statut = %d, attendu %d ; corps = %s", rec.Code, want, rec.Body.String())
	}
}

func assertJSONContentType(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	ct := rec.Header().Get("Content-Type")
	if !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, attendu application/json", ct)
	}
}

// assertErrorBody vérifie le schéma Error : {"error": "<message non vide>"}.
func assertErrorBody(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	assertJSONContentType(t, rec)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("corps d'erreur non JSON : %v ; corps = %s", err, rec.Body.String())
	}
	msg, ok := body["error"].(string)
	if !ok || msg == "" {
		t.Errorf("le corps d'erreur doit contenir un champ \"error\" non vide ; corps = %s", rec.Body.String())
	}
}

func decodeObject(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var obj map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &obj); err != nil {
		t.Fatalf("corps non JSON objet : %v ; corps = %s", err, rec.Body.String())
	}
	return obj
}

func decodeArray(t *testing.T, rec *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	var arr []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &arr); err != nil {
		t.Fatalf("corps non JSON tableau : %v ; corps = %s", err, rec.Body.String())
	}
	if arr == nil {
		t.Fatalf("corps = %s, attendu un tableau JSON (et non null)", rec.Body.String())
	}
	return arr
}

func parseDateTime(t *testing.T, field string, v any) time.Time {
	t.Helper()
	s, ok := v.(string)
	if !ok {
		t.Fatalf("%s doit être une chaîne : %v", field, v)
	}
	d, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("%s %q n'est pas au format date-time RFC 3339 : %v", field, s, err)
	}
	return d
}

// assertMovementJSON vérifie le schéma Movement (noms exacts, types).
func assertMovementJSON(t *testing.T, obj map[string]any) {
	t.Helper()
	for _, k := range []string{"id", "productId", "type", "quantity", "date", "createdAt"} {
		if _, ok := obj[k]; !ok {
			t.Errorf("champ requis %q absent : %v", k, obj)
		}
	}
	for _, k := range []string{"id", "productId", "quantity"} {
		if _, ok := obj[k].(float64); !ok {
			t.Errorf("%s doit être un entier JSON : %v", k, obj[k])
		}
	}
	if typ, ok := obj["type"].(string); !ok || (typ != "in" && typ != "out") {
		t.Errorf("type = %v, attendu \"in\" ou \"out\"", obj["type"])
	}
	parseDateTime(t, "date", obj["date"])
	parseDateTime(t, "createdAt", obj["createdAt"])
	if c, present := obj["comment"]; present {
		if s, ok := c.(string); !ok || s == "" {
			t.Errorf("comment présent doit être une chaîne non vide : %v", c)
		}
	}
	for k := range obj {
		switch k {
		case "id", "productId", "type", "quantity", "date", "comment", "createdAt":
		default:
			t.Errorf("champ inattendu %q dans Movement : %v", k, obj)
		}
	}
}

// assertStockLevelJSON vérifie le schéma StockLevel.
func assertStockLevelJSON(t *testing.T, obj map[string]any) {
	t.Helper()
	for _, k := range []string{"productId", "sku", "name", "unit", "minThreshold", "quantity", "belowThreshold"} {
		if _, ok := obj[k]; !ok {
			t.Errorf("champ requis %q absent : %v", k, obj)
		}
	}
	for _, k := range []string{"productId", "minThreshold", "quantity"} {
		if _, ok := obj[k].(float64); !ok {
			t.Errorf("%s doit être un entier JSON : %v", k, obj[k])
		}
	}
	for _, k := range []string{"sku", "name", "unit"} {
		if _, ok := obj[k].(string); !ok {
			t.Errorf("%s doit être une chaîne : %v", k, obj[k])
		}
	}
	if _, ok := obj["belowThreshold"].(bool); !ok {
		t.Errorf("belowThreshold doit être un booléen : %v", obj["belowThreshold"])
	}
}

// ---------- POST /movements : succès ----------

func TestHandler_CreateMovement_Success(t *testing.T) {
	repo := newFakeRepository()
	pid := repo.addProduct("VIS-1", "Vis", "pièce", 0)
	h := newTestServer(repo)

	body := fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 12, "date": "2026-05-30T09:15:00+02:00", "comment": "  Réception fournisseur  "}`, pid)
	rec := doRequest(t, h, http.MethodPost, "/movements", body)

	assertStatus(t, rec, http.StatusCreated)
	assertJSONContentType(t, rec)
	obj := decodeObject(t, rec)
	assertMovementJSON(t, obj)
	if obj["productId"] != float64(pid) || obj["type"] != "in" || obj["quantity"] != float64(12) {
		t.Errorf("corps = %v, attendu productId=%d type=in quantity=12", obj, pid)
	}
	if id, _ := obj["id"].(float64); id <= 0 {
		t.Errorf("id = %v, attendu > 0", obj["id"])
	}
	want := time.Date(2026, 5, 30, 7, 15, 0, 0, time.UTC)
	if d := parseDateTime(t, "date", obj["date"]); !d.Equal(want) {
		t.Errorf("date = %v, attendu l'instant %v", d, want)
	}
	if obj["comment"] != "Réception fournisseur" {
		t.Errorf("comment = %v, attendu %q (espaces retirés)", obj["comment"], "Réception fournisseur")
	}
	if repo.createCalls != 1 {
		t.Errorf("createCalls = %d, attendu 1", repo.createCalls)
	}
}

func TestHandler_CreateMovement_DefaultsAndComment(t *testing.T) {
	tests := []struct {
		name        string
		extra       string // champs JSON supplémentaires (avec virgule initiale)
		wantDate    time.Time
		wantComment *string // nil = champ comment absent de la réponse
	}{
		{name: "date absente : maintenant, commentaire absent", extra: "", wantDate: fixedNow},
		{name: "commentaire vide : absent", extra: `, "comment": ""`, wantDate: fixedNow},
		{name: "commentaire d'espaces Unicode : absent", extra: `, "comment": " \t\n 　 "`, wantDate: fixedNow},
		{
			name:        "commentaire de 500 caractères",
			extra:       `, "comment": "` + strings.Repeat("é", 500) + `"`,
			wantDate:    fixedNow,
			wantComment: strPtr(strings.Repeat("é", 500)),
		},
		{
			name:     "date dans moins de 5 minutes acceptée",
			extra:    `, "date": "` + fixedNow.Add(4*time.Minute).Format(time.RFC3339) + `"`,
			wantDate: fixedNow.Add(4 * time.Minute),
		},
		{
			name:     "date passée avec fractions de seconde",
			extra:    `, "date": "2025-12-31T23:59:59.5Z"`,
			wantDate: time.Date(2025, 12, 31, 23, 59, 59, 500_000_000, time.UTC),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			pid := repo.addProduct("VIS-1", "Vis", "pièce", 0)
			h := newTestServer(repo)

			body := fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1%s}`, pid, tt.extra)
			rec := doRequest(t, h, http.MethodPost, "/movements", body)

			assertStatus(t, rec, http.StatusCreated)
			obj := decodeObject(t, rec)
			assertMovementJSON(t, obj)
			if d := parseDateTime(t, "date", obj["date"]); !d.Equal(tt.wantDate) {
				t.Errorf("date = %v, attendu %v", d, tt.wantDate)
			}
			c, present := obj["comment"]
			if tt.wantComment == nil {
				if present {
					t.Errorf("comment = %v, attendu champ absent de la réponse", c)
				}
			} else if c != *tt.wantComment {
				t.Errorf("comment = %v, attendu %q", c, *tt.wantComment)
			}
		})
	}
}

func TestHandler_CreateMovement_OutOfStockBoundaries(t *testing.T) {
	repo := newFakeRepository()
	pid := repo.addProduct("VIS-1", "Vis", "pièce", 0)
	repo.seedMovement(pid, TypeIn, 5, fixedNow.Add(-time.Hour), "")
	h := newTestServer(repo)

	// 6 > 5 : refusé.
	rec := doRequest(t, h, http.MethodPost, "/movements", fmt.Sprintf(`{"productId": %d, "type": "out", "quantity": 6}`, pid))
	assertStatus(t, rec, http.StatusConflict)
	assertErrorBody(t, rec)

	// 5 = 5 : accepté, le stock tombe à 0.
	rec = doRequest(t, h, http.MethodPost, "/movements", fmt.Sprintf(`{"productId": %d, "type": "out", "quantity": 5}`, pid))
	assertStatus(t, rec, http.StatusCreated)
	if obj := decodeObject(t, rec); obj["type"] != "out" || obj["quantity"] != float64(5) {
		t.Errorf("corps = %v, attendu type=out quantity=5", obj)
	}

	// Stock nul : la moindre sortie est refusée, même datée dans le passé.
	rec = doRequest(t, h, http.MethodPost, "/movements", fmt.Sprintf(`{"productId": %d, "type": "out", "quantity": 1, "date": "2020-01-01T00:00:00Z"}`, pid))
	assertStatus(t, rec, http.StatusConflict)
	assertErrorBody(t, rec)
}

// ---------- POST /movements : erreurs ----------

func TestHandler_CreateMovement_Errors(t *testing.T) {
	future := fixedNow.Add(5*time.Minute + time.Second).Format(time.RFC3339)

	tests := []struct {
		name string
		body func(pid int64) string
		want int
	}{
		// corps absent ou mal formé
		{"corps absent", func(int64) string { return "" }, 400},
		{"corps d'espaces", func(int64) string { return "   \n" }, 400},
		{"JSON mal formé", func(int64) string { return `{"productId": 1,` }, 400},
		{"pas du JSON", func(int64) string { return "bonjour" }, 400},
		{"tableau au lieu d'objet", func(pid int64) string { return fmt.Sprintf(`[{"productId": %d, "type": "in", "quantity": 1}]`, pid) }, 400},
		{"null au lieu d'objet", func(int64) string { return "null" }, 400},
		{"objet vide", func(int64) string { return "{}" }, 400},
		{"données après l'objet", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1} {}`, pid) }, 400},

		// champs inconnus (sensibles à la casse)
		{"champ inconnu", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "foo": 1}`, pid)
		}, 400},
		{"champ id refusé", func(pid int64) string {
			return fmt.Sprintf(`{"id": 5, "productId": %d, "type": "in", "quantity": 1}`, pid)
		}, 400},
		{"champ createdAt refusé", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "createdAt": "2026-01-01T00:00:00Z"}`, pid)
		}, 400},
		{"ProductId (casse)", func(pid int64) string { return fmt.Sprintf(`{"ProductId": %d, "type": "in", "quantity": 1}`, pid) }, 400},
		{"productid (casse)", func(pid int64) string { return fmt.Sprintf(`{"productid": %d, "type": "in", "quantity": 1}`, pid) }, 400},
		{"Type (casse)", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "Type": "in", "quantity": 1}`, pid) }, 400},
		{"Quantity (casse)", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "in", "Quantity": 1}`, pid) }, 400},
		{"Comment (casse)", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "Comment": "x"}`, pid)
		}, 400},

		// champs manquants
		{"productId manquant", func(int64) string { return `{"type": "in", "quantity": 1}` }, 400},
		{"type manquant", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "quantity": 1}`, pid) }, 400},
		{"quantity manquante", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "in"}`, pid) }, 400},

		// champs à null
		{"productId null", func(int64) string { return `{"productId": null, "type": "in", "quantity": 1}` }, 400},
		{"type null", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": null, "quantity": 1}`, pid) }, 400},
		{"quantity null", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": null}`, pid) }, 400},
		{"date null", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "date": null}`, pid)
		}, 400},
		{"comment null", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "comment": null}`, pid)
		}, 400},

		// productId : entier strict
		{"productId décimal", func(int64) string { return `{"productId": 1.5, "type": "in", "quantity": 1}` }, 400},
		{"productId chaîne", func(pid int64) string { return fmt.Sprintf(`{"productId": "%d", "type": "in", "quantity": 1}`, pid) }, 400},
		{"productId booléen", func(int64) string { return `{"productId": true, "type": "in", "quantity": 1}` }, 400},
		{"productId hors int64", func(int64) string { return `{"productId": 9223372036854775808, "type": "in", "quantity": 1}` }, 400},

		// quantity : entier strict entre 1 et 1 000 000 000
		{"quantity décimale", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1.5}`, pid) }, 400},
		{"quantity chaîne", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": "3"}`, pid) }, 400},
		{"quantity 0", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 0}`, pid) }, 400},
		{"quantity négative", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": -1}`, pid) }, 400},
		{"quantity au-delà du maximum", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1000000001}`, pid)
		}, 400},
		{"quantity hors int64", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 99999999999999999999}`, pid)
		}, 400},

		// type
		{"type IN (casse)", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "IN", "quantity": 1}`, pid) }, 400},
		{"type vide", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "", "quantity": 1}`, pid) }, 400},
		{"type inconnu", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "transfer", "quantity": 1}`, pid)
		}, 400},
		{"type nombre", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": 1, "quantity": 1}`, pid) }, 400},

		// date
		{"date sans fuseau", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "date": "2026-05-01T10:00:00"}`, pid)
		}, 400},
		{"date sans heure", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "date": "2026-05-01"}`, pid)
		}, 400},
		{"date avec espace", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "date": "2026-05-01 10:00:00Z"}`, pid)
		}, 400},
		{"date impossible", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "date": "2026-13-01T10:00:00Z"}`, pid)
		}, 400},
		{"date texte libre", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "date": "hier"}`, pid)
		}, 400},
		{"date vide", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "date": ""}`, pid)
		}, 400},
		{"date nombre", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "date": 1717243200}`, pid)
		}, 400},
		{"date à plus de 5 minutes dans le futur", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "date": %q}`, pid, future)
		}, 400},

		// commentaire
		{"comment nombre", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "comment": 42}`, pid)
		}, 400},
		{"comment trop long", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "comment": "%s"}`, pid, strings.Repeat("é", 501))
		}, 400},

		// produit inexistant
		{"produit inexistant", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1}`, pid+999) }, 404},
		{"productId nul", func(int64) string { return `{"productId": 0, "type": "in", "quantity": 1}` }, 404},
		{"productId négatif", func(int64) string { return `{"productId": -3, "type": "in", "quantity": 1}` }, 404},

		// ordre des contrôles
		{"400 avant 404 (quantité invalide)", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 0}`, pid+999) }, 400},
		{"400 avant 404 (champ inconnu, id négatif)", func(int64) string { return `{"productId": -1, "type": "in", "quantity": 1, "x": 1}` }, 400},
		{"400 avant 404 (date future)", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "date": %q}`, pid+999, future)
		}, 400},
		{"404 avant 409 (sortie sur produit inexistant)", func(pid int64) string {
			return fmt.Sprintf(`{"productId": %d, "type": "out", "quantity": 50}`, pid+999)
		}, 404},
		{"400 avant 409 (sortie excessive, type en casse)", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "OUT", "quantity": 50}`, pid) }, 400},

		// stock insuffisant
		{"sortie supérieure au stock", func(pid int64) string { return fmt.Sprintf(`{"productId": %d, "type": "out", "quantity": 11}`, pid) }, 409},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			pid := repo.addProduct("VIS-1", "Vis", "pièce", 0)
			repo.seedMovement(pid, TypeIn, 10, fixedNow.Add(-time.Hour), "")
			before := len(repo.movements)
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/movements", tt.body(pid))

			assertStatus(t, rec, tt.want)
			assertErrorBody(t, rec)
			if len(repo.movements) != before {
				t.Errorf("aucun mouvement ne doit être enregistré (avant %d, après %d)", before, len(repo.movements))
			}
			if tt.want == http.StatusBadRequest && repo.createCalls != 0 {
				t.Errorf("une requête invalide ne doit pas atteindre le dépôt (createCalls = %d)", repo.createCalls)
			}
		})
	}
}

func TestHandler_CreateMovement_InternalError(t *testing.T) {
	repo := newFakeRepository()
	pid := repo.addProduct("VIS-1", "Vis", "pièce", 0)
	repo.failWith = errors.New("panne de base")
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodPost, "/movements", fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1}`, pid))

	assertStatus(t, rec, http.StatusInternalServerError)
	assertErrorBody(t, rec)
	if strings.Contains(rec.Body.String(), "panne de base") {
		t.Errorf("le détail de l'erreur interne ne doit pas être exposé : %s", rec.Body.String())
	}
}

// ---------- GET /movements ----------

func TestHandler_ListMovements_Empty_ReturnsEmptyArray(t *testing.T) {
	h := newTestServer(newFakeRepository())

	rec := doRequest(t, h, http.MethodGet, "/movements", "")

	assertStatus(t, rec, http.StatusOK)
	assertJSONContentType(t, rec)
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("corps = %s, attendu [] (et non null)", got)
	}
}

func TestHandler_ListMovements_SortedAndFiltered(t *testing.T) {
	repo := newFakeRepository()
	a := repo.addProduct("A", "A", "pièce", 0)
	b := repo.addProduct("B", "B", "pièce", 0)
	d1 := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 2, 1, 8, 0, 0, 0, time.UTC)
	d3 := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	m1 := repo.seedMovement(a, TypeIn, 5, d2, "")
	m2 := repo.seedMovement(b, TypeIn, 7, d3, "bon 12")
	m3 := repo.seedMovement(a, TypeIn, 3, d1, "")
	m4 := repo.seedMovement(a, TypeOut, 1, d2, "") // même date que m1, id plus grand
	h := newTestServer(repo)

	tests := []struct {
		name    string
		path    string
		wantIDs []int64
	}{
		{"tous", "/movements", []int64{m2.ID, m4.ID, m1.ID, m3.ID}},
		{"filtre produit A", fmt.Sprintf("/movements?productId=%d", a), []int64{m4.ID, m1.ID, m3.ID}},
		{"filtre produit B", fmt.Sprintf("/movements?productId=%d", b), []int64{m2.ID}},
		{"produit inexistant", "/movements?productId=9999", []int64{}},
		{"productId nul", "/movements?productId=0", []int64{}},
		{"productId négatif", "/movements?productId=-4", []int64{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(t, h, http.MethodGet, tt.path, "")

			assertStatus(t, rec, http.StatusOK)
			assertJSONContentType(t, rec)
			if len(tt.wantIDs) == 0 {
				if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
					t.Fatalf("corps = %s, attendu [] (et non null)", got)
				}
				return
			}
			list := decodeArray(t, rec)
			if len(list) != len(tt.wantIDs) {
				t.Fatalf("len = %d, attendu %d : %s", len(list), len(tt.wantIDs), rec.Body.String())
			}
			for i, id := range tt.wantIDs {
				assertMovementJSON(t, list[i])
				if list[i]["id"] != float64(id) {
					t.Errorf("[%d].id = %v, attendu %d (ordre : date décroissante puis id décroissant)", i, list[i]["id"], id)
				}
			}
		})
	}

	t.Run("champs d'un mouvement", func(t *testing.T) {
		rec := doRequest(t, h, http.MethodGet, fmt.Sprintf("/movements?productId=%d", b), "")
		assertStatus(t, rec, http.StatusOK)
		list := decodeArray(t, rec)
		if len(list) != 1 {
			t.Fatalf("len = %d, attendu 1", len(list))
		}
		o := list[0]
		if o["productId"] != float64(b) || o["type"] != "in" || o["quantity"] != float64(7) || o["comment"] != "bon 12" {
			t.Errorf("mouvement = %v", o)
		}
		if d := parseDateTime(t, "date", o["date"]); !d.Equal(d3) {
			t.Errorf("date = %v, attendu %v", d, d3)
		}
		// Un mouvement sans commentaire n'a pas de champ comment.
		rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/movements?productId=%d", a), "")
		for _, o := range decodeArray(t, rec) {
			if _, present := o["comment"]; present {
				t.Errorf("comment présent alors qu'aucun commentaire : %v", o)
			}
		}
	})
}

func TestHandler_ListMovements_InvalidProductID(t *testing.T) {
	for _, q := range []string{
		"productId=",
		"productId=abc",
		"productId=1.5",
		"productId=1e3",
		"productId=0x10",
		"productId=9223372036854775808",
		"productId=-9223372036854775809",
	} {
		t.Run(q, func(t *testing.T) {
			repo := newFakeRepository()
			repo.addProduct("A", "A", "pièce", 0)
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodGet, "/movements?"+q, "")

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
		})
	}
}

func TestHandler_ListMovements_InternalError(t *testing.T) {
	repo := newFakeRepository()
	repo.failWith = errors.New("panne")
	rec := doRequest(t, newTestServer(repo), http.MethodGet, "/movements", "")
	assertStatus(t, rec, http.StatusInternalServerError)
	assertErrorBody(t, rec)
}

// ---------- GET /stock et /stock/alerts ----------

func TestHandler_Stock_Empty(t *testing.T) {
	for _, path := range []string{"/stock", "/stock/alerts"} {
		t.Run(path, func(t *testing.T) {
			rec := doRequest(t, newTestServer(newFakeRepository()), http.MethodGet, path, "")
			assertStatus(t, rec, http.StatusOK)
			assertJSONContentType(t, rec)
			if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
				t.Errorf("corps = %s, attendu [] (et non null)", got)
			}
		})
	}
}

func TestHandler_Stock(t *testing.T) {
	repo := newFakeRepository()
	// Insertion dans le désordre ; un tri sensible à la casse donnerait AB, B-1, C, abc, zero.
	c := repo.addProduct("C", "Câble", "m", 5)          // 6 > 5 : pas d'alerte
	zero := repo.addProduct("zero", "Zéro", "pièce", 0) // seuil 0, quantité 0 : pas d'alerte
	abc := repo.addProduct("abc", "Abc", "kg", 2)       // 2 <= 2 : alerte
	b1 := repo.addProduct("B-1", "Boulon", "boîte", 1)  // aucun mouvement, 0 <= 1 : alerte
	ab := repo.addProduct("AB", "Ab", "litre", 0)       // seuil 0 : pas d'alerte

	at := fixedNow.Add(-time.Hour)
	repo.seedMovement(c, TypeIn, 10, at, "")
	repo.seedMovement(c, TypeOut, 4, at, "")
	repo.seedMovement(abc, TypeIn, 3, at, "")
	repo.seedMovement(abc, TypeOut, 1, at, "")
	repo.seedMovement(ab, TypeIn, 7, at, "")
	h := newTestServer(repo)

	type row struct {
		id        int64
		sku, name string
		unit      string
		threshold int
		qty       int64
		below     bool
	}
	all := []row{
		{ab, "AB", "Ab", "litre", 0, 7, false},
		{abc, "abc", "Abc", "kg", 2, 2, true},
		{b1, "B-1", "Boulon", "boîte", 1, 0, true},
		{c, "C", "Câble", "m", 5, 6, false},
		{zero, "zero", "Zéro", "pièce", 0, 0, false},
	}

	check := func(t *testing.T, path string, want []row) {
		t.Helper()
		rec := doRequest(t, h, http.MethodGet, path, "")
		assertStatus(t, rec, http.StatusOK)
		assertJSONContentType(t, rec)
		list := decodeArray(t, rec)
		if len(list) != len(want) {
			t.Fatalf("%s : len = %d, attendu %d : %s", path, len(list), len(want), rec.Body.String())
		}
		for i, w := range want {
			o := list[i]
			assertStockLevelJSON(t, o)
			if o["productId"] != float64(w.id) || o["sku"] != w.sku || o["name"] != w.name || o["unit"] != w.unit ||
				o["minThreshold"] != float64(w.threshold) || o["quantity"] != float64(w.qty) || o["belowThreshold"] != w.below {
				t.Errorf("%s[%d] = %v, attendu %+v", path, i, o, w)
			}
		}
	}

	t.Run("GET /stock : tous les produits, triés par SKU sans casse", func(t *testing.T) {
		check(t, "/stock", all)
	})
	t.Run("GET /stock/alerts : seulement belowThreshold, même tri", func(t *testing.T) {
		check(t, "/stock/alerts", []row{all[1], all[2]})
	})
}

func TestHandler_Stock_InternalError(t *testing.T) {
	for _, path := range []string{"/stock", "/stock/alerts"} {
		t.Run(path, func(t *testing.T) {
			repo := newFakeRepository()
			repo.failWith = errors.New("panne")
			rec := doRequest(t, newTestServer(repo), http.MethodGet, path, "")
			assertStatus(t, rec, http.StatusInternalServerError)
			assertErrorBody(t, rec)
		})
	}
}

func strPtr(s string) *string { return &s }

// ---------- POST /movements : borne inférieure de la date ----------

func TestHandler_CreateMovement_DateLowerBound(t *testing.T) {
	tests := []struct {
		name     string
		date     string
		want     int
		wantDate string // en cas de succès, instant attendu dans la réponse
	}{
		{"année 0 avec fuseau +01:00 (année -1 en UTC)", "0000-01-01T00:00:00+01:00", 400, ""},
		{"an 1", "0001-01-01T00:00:00Z", 400, ""},
		{"une microseconde avant 1900", "1899-12-31T23:59:59.999999Z", 400, ""},
		{"1900-01-01T00:30+01:00 = 1899-12-31T23:30Z", "1900-01-01T00:30:00+01:00", 400, ""},
		{"exactement 1900-01-01T00:00:00Z", "1900-01-01T00:00:00Z", 201, "1900-01-01T00:00:00Z"},
		{"1899-12-31T23:00-01:00 = 1900-01-01T00:00Z", "1899-12-31T23:00:00-01:00", 201, "1900-01-01T00:00:00Z"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			pid := repo.addProduct("VIS-1", "Vis", "pièce", 0)
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/movements",
				fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "date": %q}`, pid, tt.date))

			assertStatus(t, rec, tt.want)
			if tt.want == http.StatusBadRequest {
				assertErrorBody(t, rec)
				if repo.createCalls != 0 {
					t.Errorf("une date hors bornes ne doit pas atteindre le dépôt (createCalls = %d)", repo.createCalls)
				}
				if len(repo.movements) != 0 {
					t.Errorf("aucun mouvement ne doit être enregistré : %+v", repo.movements)
				}
				return
			}
			assertJSONContentType(t, rec)
			obj := decodeObject(t, rec)
			assertMovementJSON(t, obj)
			got := parseDateTime(t, "date", obj["date"])
			want, _ := time.Parse(time.RFC3339, tt.wantDate)
			if !got.Equal(want) {
				t.Errorf("date = %v, attendu %v", got, want)
			}

			// La liste reste lisible après l'enregistrement.
			list := doRequest(t, h, http.MethodGet, "/movements", "")
			assertStatus(t, list, http.StatusOK)
			if arr := decodeArray(t, list); len(arr) != 1 {
				t.Errorf("GET /movements : %d éléments, attendu 1", len(arr))
			}
		})
	}
}

// ---------- POST /movements : caractère U+0000 dans le commentaire ----------

func TestHandler_CreateMovement_CommentWithNUL(t *testing.T) {
	tests := []struct {
		name    string
		comment string // valeur JSON brute (avec séquence d'échappement \u0000)
	}{
		{"NUL au milieu", `"a\u0000b"`},
		{"NUL seul", `"\u0000"`},
		{"NUL entouré d'espaces", `"   \u0000   "`},
		{"NUL entouré d'espacements Unicode", `"\t\n\u0000\r\n"`},
		{"NUL en fin de texte", `"Livraison\u0000"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			pid := repo.addProduct("VIS-1", "Vis", "pièce", 0)
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/movements",
				fmt.Sprintf(`{"productId": %d, "type": "in", "quantity": 1, "comment": %s}`, pid, tt.comment))

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			if repo.createCalls != 0 {
				t.Errorf("un commentaire contenant U+0000 ne doit pas atteindre le dépôt (createCalls = %d)", repo.createCalls)
			}
		})
	}
}

// ---------- POST /movements : champ présent deux fois ----------

func TestHandler_CreateMovement_DuplicateField(t *testing.T) {
	tests := []struct {
		name string
		body string // %d = id du produit existant
	}{
		{"productId en double (valeurs différentes)", `{"productId": %[1]d, "productId": 2, "type": "in", "quantity": 1}`},
		{"productId en double (même valeur)", `{"productId": %[1]d, "type": "in", "quantity": 1, "productId": %[1]d}`},
		{"type en double", `{"productId": %[1]d, "type": "in", "type": "out", "quantity": 1}`},
		{"quantity en double", `{"productId": %[1]d, "type": "in", "quantity": 1, "quantity": 2}`},
		{"date en double", `{"productId": %[1]d, "type": "in", "quantity": 1, "date": "2026-01-01T00:00:00Z", "date": "2026-01-02T00:00:00Z"}`},
		{"comment en double", `{"productId": %[1]d, "type": "in", "quantity": 1, "comment": "a", "comment": "a"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			pid := repo.addProduct("VIS-1", "Vis", "pièce", 0)
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/movements", fmt.Sprintf(tt.body, pid))

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			if repo.createCalls != 0 {
				t.Errorf("un corps avec champ en double ne doit pas atteindre le dépôt (createCalls = %d)", repo.createCalls)
			}
		})
	}
}

// ---------- erreur de sérialisation JSON => vrai 500 ----------

// Si la réponse ne peut pas être sérialisée (ici : une date hors de l'intervalle
// [0, 9999] accepté par encoding/json, renvoyée par le dépôt), le handler doit
// répondre 500 avec un corps d'erreur JSON, et non un 2xx au corps vide ou tronqué.
func TestHandler_ListMovements_SerializationError_Returns500(t *testing.T) {
	tests := []struct {
		name string
		date time.Time
	}{
		{"année -1", time.Date(-1, 12, 31, 23, 0, 0, 0, time.UTC)},
		{"année 10000", time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			pid := repo.addProduct("VIS-1", "Vis", "pièce", 0)
			repo.seedMovement(pid, TypeIn, 5, fixedNow.Add(-time.Hour), "ok")
			repo.seedMovement(pid, TypeIn, 1, tt.date, "")
			h := newTestServer(repo)

			for _, path := range []string{"/movements", fmt.Sprintf("/movements?productId=%d", pid)} {
				rec := doRequest(t, h, http.MethodGet, path, "")

				assertStatus(t, rec, http.StatusInternalServerError)
				assertErrorBody(t, rec)
			}
		})
	}
}
