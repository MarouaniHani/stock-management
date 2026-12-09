package product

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
	NewHandler(NewService(repo)).RegisterRoutes(mux)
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

// assertProductJSON vérifie qu'un objet JSON respecte le schéma Product
// (noms de champs exacts, types, createdAt en date-time RFC 3339).
func assertProductJSON(t *testing.T, obj map[string]any) {
	t.Helper()
	for _, k := range []string{"id", "sku", "name", "unit", "minThreshold", "createdAt"} {
		if _, ok := obj[k]; !ok {
			t.Errorf("champ requis %q absent : %v", k, obj)
		}
	}
	if _, ok := obj["id"].(float64); !ok {
		t.Errorf("id doit être un entier JSON : %v", obj["id"])
	}
	for _, k := range []string{"sku", "name", "unit"} {
		if _, ok := obj[k].(string); !ok {
			t.Errorf("%s doit être une chaîne : %v", k, obj[k])
		}
	}
	if _, ok := obj["minThreshold"].(float64); !ok {
		t.Errorf("minThreshold doit être un entier JSON : %v", obj["minThreshold"])
	}
	s, ok := obj["createdAt"].(string)
	if !ok {
		t.Fatalf("createdAt doit être une chaîne : %v", obj["createdAt"])
	}
	if _, err := time.Parse(time.RFC3339, s); err != nil {
		t.Errorf("createdAt %q n'est pas au format date-time RFC 3339 : %v", s, err)
	}
}

// jsonString encode s en littéral de chaîne JSON valide (\t, \n, \r, caractères
// de contrôle échappés), contrairement à %q qui produit des échappements Go
// (\v, \x..) invalides en JSON.
func jsonString(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("encodage JSON de %q : %v", s, err)
	}
	return string(b)
}

func decodeObject(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var obj map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &obj); err != nil {
		t.Fatalf("corps non JSON objet : %v ; corps = %s", err, rec.Body.String())
	}
	return obj
}

// ---------- GET /products ----------

func TestHandler_ListProducts_Empty_ReturnsEmptyArray(t *testing.T) {
	h := newTestServer(newFakeRepository())

	rec := doRequest(t, h, http.MethodGet, "/products", "")

	assertStatus(t, rec, http.StatusOK)
	assertJSONContentType(t, rec)
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("corps = %s, attendu [] (et non null)", got)
	}
}

func TestHandler_ListProducts_SortedBySKU(t *testing.T) {
	repo := newFakeRepository()
	repo.seed("C-300", "Câble", "m", 0)
	repo.seed("A-100", "Ampoule", "pièce", 10)
	repo.seed("B-200", "Boulon", "boîte", 2)
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodGet, "/products", "")

	assertStatus(t, rec, http.StatusOK)
	assertJSONContentType(t, rec)
	var list []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("corps non JSON tableau : %v", err)
	}
	want := []string{"A-100", "B-200", "C-300"}
	if len(list) != len(want) {
		t.Fatalf("%d produits, attendu %d", len(list), len(want))
	}
	for i, sku := range want {
		assertProductJSON(t, list[i])
		if list[i]["sku"] != sku {
			t.Errorf("produit[%d].sku = %v, attendu %s", i, list[i]["sku"], sku)
		}
	}
	if list[0]["name"] != "Ampoule" || list[0]["unit"] != "pièce" || list[0]["minThreshold"] != float64(10) {
		t.Errorf("contenu du premier produit incorrect : %v", list[0])
	}
}

// GET /products trie par SKU sans tenir compte de la casse (contrat OpenAPI) ;
// la casse d'origine du SKU est conservée dans la réponse.
func TestHandler_ListProducts_SortedBySKU_CaseInsensitive(t *testing.T) {
	repo := newFakeRepository()
	repo.seed("B-1", "Boulon", "boîte", 0)
	repo.seed("abc", "Agrafe", "pièce", 0)
	repo.seed("AB", "Ampoule", "pièce", 0)
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodGet, "/products", "")

	assertStatus(t, rec, http.StatusOK)
	assertJSONContentType(t, rec)
	var list []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("corps non JSON tableau : %v", err)
	}
	want := []string{"AB", "abc", "B-1"}
	if len(list) != len(want) {
		t.Fatalf("%d produits, attendu %d", len(list), len(want))
	}
	for i, sku := range want {
		assertProductJSON(t, list[i])
		if list[i]["sku"] != sku {
			t.Errorf("produit[%d].sku = %v, attendu %s", i, list[i]["sku"], sku)
		}
	}
}

// ---------- panne du dépôt : 500 + schéma Error sur tous les endpoints ----------

func TestHandler_RepositoryFailure_Returns500(t *testing.T) {
	cases := []struct {
		name, method, path, body string
	}{
		{"GET /products", http.MethodGet, "/products", ""},
		{"POST /products", http.MethodPost, "/products", `{"sku":"VIS-001","name":"Vis","unit":"pièce"}`},
		{"GET /products/{id}", http.MethodGet, "/products/1", ""},
		{"PATCH /products/{id}", http.MethodPatch, "/products/1", `{"name":"Vis inox"}`},
		{"DELETE /products/{id}", http.MethodDelete, "/products/1", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := newFakeRepository()
			repo.seed("VIS-000", "Vis", "pièce", 0) // id 1
			repo.failWith = errors.New("panne base")
			h := newTestServer(repo)

			rec := doRequest(t, h, c.method, c.path, c.body)

			assertStatus(t, rec, http.StatusInternalServerError)
			assertErrorBody(t, rec)
		})
	}
}

// ---------- POST /products ----------

func TestHandler_CreateProduct_Success(t *testing.T) {
	repo := newFakeRepository()
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodPost, "/products",
		`{"sku":"VIS-001","name":"Vis à bois 4x40","unit":"pièce","minThreshold":50}`)

	assertStatus(t, rec, http.StatusCreated)
	assertJSONContentType(t, rec)
	obj := decodeObject(t, rec)
	assertProductJSON(t, obj)
	if obj["sku"] != "VIS-001" || obj["name"] != "Vis à bois 4x40" || obj["unit"] != "pièce" || obj["minThreshold"] != float64(50) {
		t.Errorf("produit renvoyé incorrect : %v", obj)
	}
	id, _ := obj["id"].(float64)
	if id <= 0 {
		t.Errorf("id attribué invalide : %v", obj["id"])
	}
	if len(repo.products) != 1 {
		t.Fatalf("%d produits en dépôt, attendu 1", len(repo.products))
	}
	wantLocation := fmt.Sprintf("/products/%d", repo.products[0].ID)
	if got := rec.Header().Get("Location"); got != wantLocation {
		t.Errorf("Location = %q, attendu %q", got, wantLocation)
	}
	if int64(id) != repo.products[0].ID {
		t.Errorf("id renvoyé = %v, id enregistré = %d", obj["id"], repo.products[0].ID)
	}
}

// L'en-tête Location pointe exactement vers le produit créé, y compris
// quand ce n'est pas le premier (id > 1).
func TestHandler_CreateProduct_LocationHeader(t *testing.T) {
	repo := newFakeRepository()
	repo.seed("A-100", "Ampoule", "pièce", 0) // id 1
	repo.seed("B-200", "Boulon", "boîte", 0)  // id 2
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodPost, "/products", `{"sku":"C-300","name":"Câble","unit":"m"}`)

	assertStatus(t, rec, http.StatusCreated)
	obj := decodeObject(t, rec)
	if obj["id"] != float64(3) {
		t.Fatalf("id = %v, attendu 3", obj["id"])
	}
	if got := rec.Header().Get("Location"); got != "/products/3" {
		t.Errorf("Location = %q, attendu %q", got, "/products/3")
	}
}

func TestHandler_CreateProduct_DefaultThresholdIsZero(t *testing.T) {
	h := newTestServer(newFakeRepository())

	rec := doRequest(t, h, http.MethodPost, "/products", `{"sku":"VIS-002","name":"Vis","unit":"pièce"}`)

	assertStatus(t, rec, http.StatusCreated)
	obj := decodeObject(t, rec)
	assertProductJSON(t, obj)
	if obj["minThreshold"] != float64(0) {
		t.Errorf("minThreshold = %v, attendu 0", obj["minThreshold"])
	}
}

func TestHandler_CreateProduct_MaxLengthsCountCharacters(t *testing.T) {
	h := newTestServer(newFakeRepository())
	body := fmt.Sprintf(`{"sku":%q,"name":%q,"unit":%q}`,
		strings.Repeat("S", 50), strings.Repeat("é", 200), strings.Repeat("è", 20))

	rec := doRequest(t, h, http.MethodPost, "/products", body)

	assertStatus(t, rec, http.StatusCreated)
}

func TestHandler_CreateProduct_ThenGetByID(t *testing.T) {
	h := newTestServer(newFakeRepository())

	rec := doRequest(t, h, http.MethodPost, "/products", `{"sku":"VIS-003","name":"Vis","unit":"pièce"}`)
	assertStatus(t, rec, http.StatusCreated)
	created := decodeObject(t, rec)
	location := rec.Header().Get("Location")
	if want := fmt.Sprintf("/products/%d", int64(created["id"].(float64))); location != want {
		t.Fatalf("Location = %q, attendu %q", location, want)
	}

	rec = doRequest(t, h, http.MethodGet, location, "")
	assertStatus(t, rec, http.StatusOK)
	got := decodeObject(t, rec)
	if got["sku"] != "VIS-003" || got["id"] != created["id"] {
		t.Errorf("produit lu = %v, créé = %v", got, created)
	}
}

func TestHandler_CreateProduct_Validation(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"corps vide", ``},
		{"JSON malformé", `{"sku":"VIS-001",`},
		{"corps qui n'est pas un objet", `["VIS-001"]`},
		{"sku manquant", `{"name":"Vis","unit":"pièce"}`},
		{"sku vide", `{"sku":"","name":"Vis","unit":"pièce"}`},
		{"sku trop long (51)", fmt.Sprintf(`{"sku":%q,"name":"Vis","unit":"pièce"}`, strings.Repeat("S", 51))},
		{"sku non chaîne", `{"sku":123,"name":"Vis","unit":"pièce"}`},
		{"nom manquant", `{"sku":"VIS-001","unit":"pièce"}`},
		{"nom vide", `{"sku":"VIS-001","name":"","unit":"pièce"}`},
		{"nom trop long (201)", fmt.Sprintf(`{"sku":"VIS-001","name":%q,"unit":"pièce"}`, strings.Repeat("n", 201))},
		{"unité manquante", `{"sku":"VIS-001","name":"Vis"}`},
		{"unité vide", `{"sku":"VIS-001","name":"Vis","unit":""}`},
		{"unité trop longue (21)", fmt.Sprintf(`{"sku":"VIS-001","name":"Vis","unit":%q}`, strings.Repeat("u", 21))},
		{"seuil négatif", `{"sku":"VIS-001","name":"Vis","unit":"pièce","minThreshold":-1}`},
		{"seuil décimal", `{"sku":"VIS-001","name":"Vis","unit":"pièce","minThreshold":1.5}`},
		{"seuil chaîne", `{"sku":"VIS-001","name":"Vis","unit":"pièce","minThreshold":"10"}`},
		// valeurs faites uniquement d'espaces = vides
		{"sku fait uniquement d'espaces", `{"sku":"   ","name":"Vis","unit":"pièce"}`},
		{"nom fait uniquement d'espaces", `{"sku":"VIS-001","name":"   ","unit":"pièce"}`},
		{"unité faite uniquement d'espaces", `{"sku":"VIS-001","name":"Vis","unit":"   "}`},
		// longueurs mesurées après retrait des espaces
		{"sku trop long après retrait (51)", fmt.Sprintf(`{"sku":%q,"name":"Vis","unit":"pièce"}`, " "+strings.Repeat("S", 51)+" ")},
		{"nom trop long après retrait (201)", fmt.Sprintf(`{"sku":"VIS-001","name":%q,"unit":"pièce"}`, " "+strings.Repeat("n", 201)+" ")},
		{"unité trop longue après retrait (21)", fmt.Sprintf(`{"sku":"VIS-001","name":"Vis","unit":%q}`, " "+strings.Repeat("u", 21)+" ")},
		// champs inconnus refusés
		{"champ inconnu", `{"sku":"VIS-001","name":"Vis","unit":"pièce","color":"rouge"}`},
		{"champ id fourni", `{"id":5,"sku":"VIS-001","name":"Vis","unit":"pièce"}`},
		{"champ createdAt fourni", `{"sku":"VIS-001","name":"Vis","unit":"pièce","createdAt":"2026-01-15T10:30:00Z"}`},
		{"champ inconnu à null", `{"sku":"VIS-001","name":"Vis","unit":"pièce","extra":null}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/products", tt.body)

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			if len(repo.products) != 0 {
				t.Errorf("aucun produit ne doit être créé")
			}
		})
	}
}

// Espaces au début et à la fin de sku, name et unit retirés avant
// validation et enregistrement.
func TestHandler_CreateProduct_TrimsSpaces(t *testing.T) {
	repo := newFakeRepository()
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodPost, "/products",
		`{"sku":"  ABC-1  ","name":"  Vis à bois  ","unit":"  pièce  "}`)

	assertStatus(t, rec, http.StatusCreated)
	obj := decodeObject(t, rec)
	assertProductJSON(t, obj)
	if obj["sku"] != "ABC-1" || obj["name"] != "Vis à bois" || obj["unit"] != "pièce" {
		t.Errorf("produit renvoyé = %v, attendu sku=ABC-1 name=\"Vis à bois\" unit=pièce", obj)
	}
	if len(repo.products) != 1 {
		t.Fatalf("%d produits en dépôt, attendu 1", len(repo.products))
	}
	if s := repo.products[0]; s.SKU != "ABC-1" || s.Name != "Vis à bois" || s.Unit != "pièce" {
		t.Errorf("produit enregistré = %+v", s)
	}

	// relu via GET : valeurs nettoyées
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/products/%d", repo.products[0].ID), "")
	assertStatus(t, rec, http.StatusOK)
	if got := decodeObject(t, rec); got["sku"] != "ABC-1" {
		t.Errorf("sku relu = %v, attendu ABC-1", got["sku"])
	}
}

// Noms de champs sensibles à la casse : "SKU", "Name", "UNIT", "MinThreshold"...
// sont des champs inconnus (400), même quand encoding/json les associerait
// sinon au bon champ, et même accompagnés des champs corrects.
func TestHandler_CreateProduct_FieldNamesAreCaseSensitive(t *testing.T) {
	tests := []struct{ name, body string }{
		// casse fautive seule : encoding/json l'accepterait sans contrôle explicite
		{"SKU en majuscules", `{"SKU":"A","name":"n","unit":"u"}`},
		{"Name avec majuscule", `{"sku":"A","Name":"n","unit":"u"}`},
		{"UNIT en majuscules", `{"sku":"A","name":"n","UNIT":"u"}`},
		{"MinThreshold avec majuscule", `{"sku":"A","name":"n","unit":"u","MinThreshold":5}`},
		{"tous les champs en mauvaise casse", `{"Sku":"A","NAME":"n","Unit":"u","MINTHRESHOLD":1}`},
		// casse fautive à côté du champ correct
		{"sku et SKU", `{"sku":"A","SKU":"B","name":"n","unit":"u"}`},
		{"SKU puis sku", `{"SKU":"B","sku":"A","name":"n","unit":"u"}`},
		{"name et Name", `{"sku":"A","name":"n","Name":"m","unit":"u"}`},
		{"unit et UNIT", `{"sku":"A","name":"n","unit":"u","UNIT":"v"}`},
		{"minThreshold et MinThreshold", `{"sku":"A","name":"n","unit":"u","minThreshold":1,"MinThreshold":5}`},
		{"champs corrects et MinThreshold en plus", `{"sku":"A","name":"n","unit":"u","MinThreshold":0}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/products", tt.body)

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			if len(repo.products) != 0 || repo.createCalls != 0 {
				t.Errorf("aucun produit ne doit être créé (produits=%d, appels Create=%d)", len(repo.products), repo.createCalls)
			}
		})
	}
}

// Tous les espacements Unicode (tabulation, retours à la ligne, espace
// insécable, etc.) sont retirés au début et à la fin de sku, name et unit ;
// ceux à l'intérieur sont conservés. Les corps utilisent les échappements JSON.
func TestHandler_CreateProduct_TrimsUnicodeSpaces(t *testing.T) {
	tests := []struct {
		name, body                  string
		wantSKU, wantName, wantUnit string
	}{
		{
			"tabulation, retours à la ligne et espace insécable",
			`{"sku":"\tABC-1\n","name":" Vis à bois\r\n","unit":"\r\n\tpièce "}`,
			"ABC-1", "Vis à bois", "pièce",
		},
		{
			"autres espacements Unicode (\\v, \\f, U+0085, U+2003, U+202F, U+3000)",
			`{"sku":"\u000b\fABC-2\u0085","name":" Vis　","unit":" pièce "}`,
			"ABC-2", "Vis", "pièce",
		},
		{
			"espacements intérieurs conservés",
			`{"sku":"\tA B\n","name":" Vis\tà\nbois\r\n","unit":" m 2 "}`,
			"A B", "Vis\tà\nbois", "m 2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/products", tt.body)

			assertStatus(t, rec, http.StatusCreated)
			obj := decodeObject(t, rec)
			assertProductJSON(t, obj)
			if obj["sku"] != tt.wantSKU || obj["name"] != tt.wantName || obj["unit"] != tt.wantUnit {
				t.Errorf("produit renvoyé = %q/%q/%q, attendu %q/%q/%q",
					obj["sku"], obj["name"], obj["unit"], tt.wantSKU, tt.wantName, tt.wantUnit)
			}
			if len(repo.products) != 1 {
				t.Fatalf("%d produits en dépôt, attendu 1", len(repo.products))
			}
			if s := repo.products[0]; s.SKU != tt.wantSKU || s.Name != tt.wantName || s.Unit != tt.wantUnit {
				t.Errorf("produit enregistré = %+v", s)
			}
		})
	}
}

func TestHandler_CreateProduct_UnicodeSpacesValidation(t *testing.T) {
	tests := []struct{ name, body string }{
		{"sku fait uniquement d'espacements Unicode", `{"sku":"\t\n\r\n ","name":"Vis","unit":"pièce"}`},
		{"nom fait uniquement d'espacements Unicode", `{"sku":"VIS-001","name":" \t\r\n","unit":"pièce"}`},
		{"unité faite uniquement d'espacements Unicode", `{"sku":"VIS-001","name":"Vis","unit":"\r\n \t"}`},
		{"sku fait uniquement de U+2003 et U+3000", `{"sku":" 　","name":"Vis","unit":"pièce"}`},
		{"sku trop long après retrait Unicode (51)", `{"sku":"\t` + strings.Repeat("S", 51) + `\n","name":"Vis","unit":"pièce"}`},
		{"nom trop long après retrait Unicode (201)", `{"sku":"VIS-001","name":" ` + strings.Repeat("n", 201) + `\r\n","unit":"pièce"}`},
		{"unité trop longue après retrait Unicode (21)", `{"sku":"VIS-001","name":"Vis","unit":"\t` + strings.Repeat("u", 21) + ` "}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/products", tt.body)

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			if len(repo.products) != 0 {
				t.Errorf("aucun produit ne doit être créé")
			}
		})
	}
}

func TestHandler_CreateProduct_MaxLengthsMeasuredAfterUnicodeTrim(t *testing.T) {
	repo := newFakeRepository()
	h := newTestServer(repo)
	sku, name, unit := strings.Repeat("S", 50), strings.Repeat("é", 200), strings.Repeat("è", 20)
	body := `{"sku":"\t` + sku + `\n","name":" ` + name + `\r\n","unit":"\r\n` + unit + ` \t"}`

	rec := doRequest(t, h, http.MethodPost, "/products", body)

	assertStatus(t, rec, http.StatusCreated)
	obj := decodeObject(t, rec)
	if obj["sku"] != sku || obj["name"] != name || obj["unit"] != unit {
		t.Errorf("valeurs renvoyées non nettoyées : %q", obj)
	}
}

func TestHandler_CreateProduct_MaxLengthsMeasuredAfterTrim(t *testing.T) {
	repo := newFakeRepository()
	h := newTestServer(repo)
	sku, name, unit := strings.Repeat("S", 50), strings.Repeat("é", 200), strings.Repeat("è", 20)
	body := fmt.Sprintf(`{"sku":%q,"name":%q,"unit":%q}`, "  "+sku+"  ", " "+name+" ", "   "+unit+"   ")

	rec := doRequest(t, h, http.MethodPost, "/products", body)

	assertStatus(t, rec, http.StatusCreated)
	obj := decodeObject(t, rec)
	if obj["sku"] != sku || obj["name"] != name || obj["unit"] != unit {
		t.Errorf("valeurs renvoyées non nettoyées : %v", obj)
	}
}

// Unicité du SKU insensible à la casse (et comparée après retrait des espaces).
func TestHandler_CreateProduct_DuplicateSKU_Returns409(t *testing.T) {
	tests := []struct {
		name, first, second string
	}{
		{"même SKU", "VIS-001", "VIS-001"},
		{"abc puis ABC", "abc", "ABC"},
		{"ABC puis abc", "ABC", "abc"},
		{"casse mélangée", "Vis-001", "vIS-001"},
		{"espaces et casse différente", "abc", "  ABC  "},
		{"tabulation, retour à la ligne et casse différente", "abc", "\tABC\n"},
		{"espace insécable, CRLF et casse différente", "ABC", " abc\r\n"},
		{"premier SKU entouré d'espacements Unicode", "\tabc ", "ABC"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/products",
				fmt.Sprintf(`{"sku":%s,"name":"Vis","unit":"pièce"}`, jsonString(t, tt.first)))
			assertStatus(t, rec, http.StatusCreated)
			if len(repo.products) != 1 {
				t.Fatalf("%d produits après la première création, attendu 1", len(repo.products))
			}
			first := repo.products[0]

			rec = doRequest(t, h, http.MethodPost, "/products",
				fmt.Sprintf(`{"sku":%s,"name":"Autre vis","unit":"pièce"}`, jsonString(t, tt.second)))

			assertStatus(t, rec, http.StatusConflict)
			assertErrorBody(t, rec)
			if len(repo.products) != 1 || repo.products[0] != first {
				t.Errorf("le dépôt ne doit pas être modifié : %+v", repo.products)
			}
		})
	}
}

// Le SKU est enregistré et renvoyé avec la casse envoyée.
func TestHandler_CreateProduct_PreservesSKUCase(t *testing.T) {
	repo := newFakeRepository()
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodPost, "/products", `{"sku":"AbC-1x","name":"Vis","unit":"pièce"}`)

	assertStatus(t, rec, http.StatusCreated)
	if obj := decodeObject(t, rec); obj["sku"] != "AbC-1x" {
		t.Errorf("sku renvoyé = %v, attendu AbC-1x", obj["sku"])
	}
	if len(repo.products) != 1 {
		t.Fatalf("%d produits en dépôt, attendu 1", len(repo.products))
	}
	if repo.products[0].SKU != "AbC-1x" {
		t.Errorf("sku enregistré = %q, attendu AbC-1x", repo.products[0].SKU)
	}
}

// ---------- GET /products/{id} ----------

func TestHandler_GetProduct_Success(t *testing.T) {
	repo := newFakeRepository()
	repo.seed("A-100", "Ampoule", "pièce", 0)
	p := repo.seed("B-200", "Boulon", "boîte", 7)
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodGet, fmt.Sprintf("/products/%d", p.ID), "")

	assertStatus(t, rec, http.StatusOK)
	assertJSONContentType(t, rec)
	obj := decodeObject(t, rec)
	assertProductJSON(t, obj)
	if obj["id"] != float64(p.ID) || obj["sku"] != "B-200" || obj["name"] != "Boulon" ||
		obj["unit"] != "boîte" || obj["minThreshold"] != float64(7) {
		t.Errorf("produit = %v", obj)
	}
	if obj["createdAt"] != "2026-01-15T10:30:00Z" {
		t.Errorf("createdAt = %v, attendu 2026-01-15T10:30:00Z", obj["createdAt"])
	}
}

func TestHandler_GetProduct_NotFound(t *testing.T) {
	h := newTestServer(newFakeRepository())

	rec := doRequest(t, h, http.MethodGet, "/products/9999", "")

	assertStatus(t, rec, http.StatusNotFound)
	assertErrorBody(t, rec)
}

// Un id de chemin qui n'est pas un entier donne exactement 400 + schéma Error,
// sur GET, PATCH et DELETE, et le dépôt n'est pas modifié.
func TestHandler_InvalidID_Returns400(t *testing.T) {
	cases := []struct{ method, body string }{
		{http.MethodGet, ""},
		{http.MethodPatch, `{"name":"X"}`},
		{http.MethodDelete, ""},
	}
	for _, c := range cases {
		for _, id := range []string{"abc", "1.5", "1e3", "12abc", "0x1"} {
			t.Run(c.method+" "+id, func(t *testing.T) {
				repo := newFakeRepository()
				p := repo.seed("VIS-001", "Vis", "pièce", 10) // id 1
				h := newTestServer(repo)

				rec := doRequest(t, h, c.method, "/products/"+id, c.body)

				assertStatus(t, rec, http.StatusBadRequest)
				assertErrorBody(t, rec)
				if repo.updateCalls != 0 || repo.deleteCalls != 0 {
					t.Errorf("le dépôt ne doit pas être appelé (update=%d, delete=%d)", repo.updateCalls, repo.deleteCalls)
				}
				if len(repo.products) != 1 || repo.products[0] != p {
					t.Errorf("le dépôt ne doit pas être modifié : %+v", repo.products)
				}
			})
		}
	}
}

// Un id qui dépasse la limite d'un int64 donne 400 + schéma Error sur GET,
// PATCH et DELETE ; le dépôt n'est pas appelé (Update/Delete) ni modifié.
func TestHandler_IDOverflowsInt64_Returns400(t *testing.T) {
	cases := []struct{ method, body string }{
		{http.MethodGet, ""},
		{http.MethodPatch, `{"name":"X"}`},
		{http.MethodDelete, ""},
	}
	for _, c := range cases {
		for _, id := range []string{"9223372036854775808", "99999999999999999999"} {
			t.Run(c.method+" "+id, func(t *testing.T) {
				repo := newFakeRepository()
				p := repo.seed("VIS-001", "Vis", "pièce", 10) // id 1
				h := newTestServer(repo)

				rec := doRequest(t, h, c.method, "/products/"+id, c.body)

				assertStatus(t, rec, http.StatusBadRequest)
				assertErrorBody(t, rec)
				if repo.updateCalls != 0 || repo.deleteCalls != 0 {
					t.Errorf("le dépôt ne doit pas être appelé (update=%d, delete=%d)", repo.updateCalls, repo.deleteCalls)
				}
				if len(repo.products) != 1 || repo.products[0] != p {
					t.Errorf("le dépôt ne doit pas être modifié : %+v", repo.products)
				}
			})
		}
	}
}

// Un id nul ou négatif (jusqu'au plus petit int64) donne 404 + schéma Error ;
// le plus grand int64 est un id valide mais inexistant : 404 aussi.
// Dans tous les cas, rien n'est modifié.
func TestHandler_BoundaryIDs_Return404(t *testing.T) {
	cases := []struct{ method, body string }{
		{http.MethodGet, ""},
		{http.MethodPatch, `{"name":"X"}`},
		{http.MethodDelete, ""},
	}
	for _, c := range cases {
		for _, id := range []string{"0", "-1", "-9223372036854775808", "9223372036854775807"} {
			t.Run(c.method+" "+id, func(t *testing.T) {
				repo := newFakeRepository()
				p := repo.seed("VIS-001", "Vis", "pièce", 10) // id 1
				h := newTestServer(repo)

				rec := doRequest(t, h, c.method, "/products/"+id, c.body)

				assertStatus(t, rec, http.StatusNotFound)
				assertErrorBody(t, rec)
				if len(repo.products) != 1 || repo.products[0] != p {
					t.Errorf("le dépôt ne doit pas être modifié : %+v", repo.products)
				}
			})
		}
	}
}

// ---------- PATCH /products/{id} ----------

func TestHandler_UpdateProduct_Success(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		wantName      string
		wantUnit      string
		wantThreshold float64
	}{
		{"nom seul", `{"name":"Vis inox"}`, "Vis inox", "pièce", 10},
		{"unité seule", `{"unit":"boîte"}`, "Vis", "boîte", 10},
		{"seuil seul", `{"minThreshold":25}`, "Vis", "pièce", 25},
		{"seuil remis à 0", `{"minThreshold":0}`, "Vis", "pièce", 0},
		{"tous les champs", `{"name":"Écrou","unit":"kg","minThreshold":3}`, "Écrou", "kg", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			p := repo.seed("VIS-001", "Vis", "pièce", 10)
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPatch, fmt.Sprintf("/products/%d", p.ID), tt.body)

			assertStatus(t, rec, http.StatusOK)
			assertJSONContentType(t, rec)
			obj := decodeObject(t, rec)
			assertProductJSON(t, obj)
			if obj["id"] != float64(p.ID) || obj["sku"] != "VIS-001" {
				t.Errorf("id/sku ne doivent pas changer : %v", obj)
			}
			if obj["name"] != tt.wantName || obj["unit"] != tt.wantUnit || obj["minThreshold"] != tt.wantThreshold {
				t.Errorf("produit = %v, attendu name=%s unit=%s minThreshold=%v", obj, tt.wantName, tt.wantUnit, tt.wantThreshold)
			}

			// la modification est persistée
			stored, _ := repo.Get(t.Context(), p.ID)
			if stored.Name != tt.wantName || stored.Unit != tt.wantUnit || float64(stored.MinThreshold) != tt.wantThreshold {
				t.Errorf("produit stocké = %+v", stored)
			}
		})
	}
}

func TestHandler_UpdateProduct_TrimsSpaces(t *testing.T) {
	tests := []struct {
		name, body         string
		wantName, wantUnit string
	}{
		{"nom et unité entourés d'espaces", `{"name":"  Vis inox  ","unit":"  boîte  "}`, "Vis inox", "boîte"},
		{"espaces intérieurs conservés", `{"name":" Vis  inox "}`, "Vis  inox", "pièce"},
		{
			"longueurs maximales mesurées après retrait",
			fmt.Sprintf(`{"name":%q,"unit":%q}`, "  "+strings.Repeat("é", 200)+"  ", " "+strings.Repeat("è", 20)+" "),
			strings.Repeat("é", 200), strings.Repeat("è", 20),
		},
		// tous les espacements Unicode (échappements JSON)
		{"tabulation, retours à la ligne et espace insécable", `{"name":"\tVis inox\r\n","unit":" boîte\n"}`, "Vis inox", "boîte"},
		{"autres espacements Unicode", `{"name":"\u000b\fVis inox\u0085","unit":" boîte　"}`, "Vis inox", "boîte"},
		{"espacements Unicode intérieurs conservés", `{"name":" Vis\tinox\n","unit":"\r\nm 2\t"}`, "Vis\tinox", "m 2"},
		{
			"longueurs maximales mesurées après retrait Unicode",
			`{"name":"\r\n` + strings.Repeat("é", 200) + ` ","unit":"\t` + strings.Repeat("è", 20) + `\n"}`,
			strings.Repeat("é", 200), strings.Repeat("è", 20),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			p := repo.seed("VIS-001", "Vis", "pièce", 10)
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPatch, fmt.Sprintf("/products/%d", p.ID), tt.body)

			assertStatus(t, rec, http.StatusOK)
			obj := decodeObject(t, rec)
			assertProductJSON(t, obj)
			if obj["name"] != tt.wantName || obj["unit"] != tt.wantUnit {
				t.Errorf("produit renvoyé = %v, attendu name=%q unit=%q", obj, tt.wantName, tt.wantUnit)
			}
			stored, _ := repo.Get(t.Context(), p.ID)
			if stored.Name != tt.wantName || stored.Unit != tt.wantUnit {
				t.Errorf("produit enregistré = %+v", stored)
			}
		})
	}
}

func TestHandler_UpdateProduct_Validation(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"corps absent", ``},
		{"objet vide", `{}`},
		{"JSON malformé", `{"name":`},
		{"corps qui n'est pas un objet", `"Vis"`},
		{"nom vide", `{"name":""}`},
		{"nom trop long (201)", fmt.Sprintf(`{"name":%q}`, strings.Repeat("n", 201))},
		{"nom null", `{"name":null}`},
		{"nom non chaîne", `{"name":42}`},
		{"unité vide", `{"unit":""}`},
		{"unité trop longue (21)", fmt.Sprintf(`{"unit":%q}`, strings.Repeat("u", 21))},
		{"unité null", `{"unit":null}`},
		{"seuil négatif", `{"minThreshold":-1}`},
		{"seuil décimal", `{"minThreshold":2.5}`},
		{"seuil chaîne", `{"minThreshold":"3"}`},
		{"seuil null", `{"minThreshold":null}`},
		{"un champ valide et un invalide", `{"name":"Vis inox","minThreshold":-1}`},
		// valeurs faites uniquement d'espaces = vides ; longueurs après retrait
		{"nom fait uniquement d'espaces", `{"name":"   "}`},
		{"unité faite uniquement d'espaces", `{"unit":"   "}`},
		{"nom trop long après retrait (201)", fmt.Sprintf(`{"name":%q}`, " "+strings.Repeat("n", 201)+" ")},
		{"unité trop longue après retrait (21)", fmt.Sprintf(`{"unit":%q}`, " "+strings.Repeat("u", 21)+" ")},
		{"nom fait uniquement d'espacements Unicode", `{"name":"\t\n\r\n "}`},
		{"unité faite uniquement d'espacements Unicode", `{"unit":" \r\n\t"}`},
		{"nom fait uniquement de U+2003 et U+3000", `{"name":" 　"}`},
		{"nom trop long après retrait Unicode (201)", `{"name":"\t` + strings.Repeat("n", 201) + ` "}`},
		{"unité trop longue après retrait Unicode (21)", `{"unit":"\r\n` + strings.Repeat("u", 21) + `\n"}`},
		// noms de champs sensibles à la casse (encoding/json les accepterait sinon)
		{"Name avec majuscule", `{"Name":"X"}`},
		{"Name avec majuscule (nouvelle valeur)", `{"Name":"nouveau"}`},
		{"Unit avec majuscule", `{"Unit":"X"}`},
		{"MINTHRESHOLD en majuscules", `{"MINTHRESHOLD":1}`},
		{"MinThreshold avec majuscule", `{"MinThreshold":5}`},
		{"Sku avec majuscule", `{"Sku":"X"}`},
		{"SKU en majuscules avec un champ valide", `{"SKU":"X","name":"Vis inox"}`},
		{"champ valide et Unit en mauvaise casse", `{"name":"Vis inox","Unit":"kg"}`},
		{"Name en mauvaise casse et seuil valide", `{"minThreshold":3,"Name":"X"}`},
		{"name et NAME", `{"name":"Vis inox","NAME":"Autre"}`},
		{"NAME puis name", `{"NAME":"Autre","name":"Vis inox"}`},
		// sku refusé (le SKU ne change pas)
		{"sku seul", `{"sku":"X"}`},
		{"sku identique à l'actuel", `{"sku":"VIS-001"}`},
		{"sku avec un champ valide", `{"sku":"AUTRE","name":"Vis inox"}`},
		{"sku avec tous les champs valides", `{"sku":"AUTRE","name":"Vis inox","unit":"kg","minThreshold":3}`},
		{"sku à null", `{"sku":null,"name":"Vis inox"}`},
		// autres champs inconnus refusés
		{"champ inconnu seul", `{"color":"rouge"}`},
		{"champ inconnu avec un champ valide", `{"name":"Vis inox","color":"rouge"}`},
		{"champ id fourni", `{"id":2,"name":"Vis inox"}`},
		{"champ createdAt fourni", `{"createdAt":"2026-01-15T10:30:00Z","name":"Vis inox"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			p := repo.seed("VIS-001", "Vis", "pièce", 10)
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPatch, fmt.Sprintf("/products/%d", p.ID), tt.body)

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			stored, _ := repo.Get(t.Context(), p.ID)
			if stored != p {
				t.Errorf("le produit ne doit pas être modifié : %+v", stored)
			}
		})
	}
}

func TestHandler_UpdateProduct_NotFound(t *testing.T) {
	h := newTestServer(newFakeRepository())

	rec := doRequest(t, h, http.MethodPatch, "/products/9999", `{"name":"Vis inox"}`)

	assertStatus(t, rec, http.StatusNotFound)
	assertErrorBody(t, rec)
}

// ---------- DELETE /products/{id} ----------

func TestHandler_DeleteProduct_Success(t *testing.T) {
	repo := newFakeRepository()
	p := repo.seed("VIS-001", "Vis", "pièce", 0)
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodDelete, fmt.Sprintf("/products/%d", p.ID), "")

	assertStatus(t, rec, http.StatusNoContent)
	if rec.Body.Len() != 0 {
		t.Errorf("une réponse 204 ne doit pas avoir de corps : %q", rec.Body.String())
	}

	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/products/%d", p.ID), "")
	assertStatus(t, rec, http.StatusNotFound)
}

func TestHandler_DeleteProduct_NotFound(t *testing.T) {
	h := newTestServer(newFakeRepository())

	rec := doRequest(t, h, http.MethodDelete, "/products/9999", "")

	assertStatus(t, rec, http.StatusNotFound)
	assertErrorBody(t, rec)
}

func TestHandler_DeleteProduct_WithMovements_Returns409(t *testing.T) {
	repo := newFakeRepository()
	p := repo.seed("VIS-001", "Vis", "pièce", 0)
	repo.withMovements[p.ID] = true
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodDelete, fmt.Sprintf("/products/%d", p.ID), "")

	assertStatus(t, rec, http.StatusConflict)
	assertErrorBody(t, rec)
	if len(repo.products) != 1 {
		t.Errorf("le produit ne doit pas être supprimé")
	}
}

func TestHandler_DeleteProduct_DeletingTwice_SecondIs404(t *testing.T) {
	repo := newFakeRepository()
	p := repo.seed("VIS-001", "Vis", "pièce", 0)
	h := newTestServer(repo)
	path := fmt.Sprintf("/products/%d", p.ID)

	assertStatus(t, doRequest(t, h, http.MethodDelete, path, ""), http.StatusNoContent)
	rec := doRequest(t, h, http.MethodDelete, path, "")
	assertStatus(t, rec, http.StatusNotFound)
	assertErrorBody(t, rec)
}

// ---------- routage ----------

func TestHandler_MethodNotAllowed(t *testing.T) {
	h := newTestServer(newFakeRepository())
	for _, c := range []struct{ method, path string }{
		{http.MethodPut, "/products"},
		{http.MethodDelete, "/products"},
		{http.MethodPost, "/products/1"},
		{http.MethodPut, "/products/1"},
	} {
		rec := doRequest(t, h, c.method, c.path, "")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s : statut = %d, attendu 405", c.method, c.path, rec.Code)
		}
	}
}

// ---------- caractère U+0000 (NUL) => 400 ----------

// Les corps contiennent la séquence d'échappement JSON \u0000 (un octet NUL brut
// serait déjà du JSON invalide).
func TestHandler_CreateProduct_RejectsNUL(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"sku avec NUL", `{"sku":"VIS\u0000001","name":"Vis","unit":"pièce"}`},
		{"sku NUL seul", `{"sku":"\u0000","name":"Vis","unit":"pièce"}`},
		{"sku NUL entouré d'espaces", `{"sku":"  \u0000  ","name":"Vis","unit":"pièce"}`},
		{"nom avec NUL", `{"sku":"VIS-001","name":"Vis\u0000inox","unit":"pièce"}`},
		{"nom NUL seul", `{"sku":"VIS-001","name":"\u0000","unit":"pièce"}`},
		{"nom NUL entouré d'espaces", `{"sku":"VIS-001","name":"\t\u0000\n","unit":"pièce"}`},
		{"unité avec NUL", `{"sku":"VIS-001","name":"Vis","unit":"kg\u0000"}`},
		{"unité NUL seul", `{"sku":"VIS-001","name":"Vis","unit":"\u0000"}`},
		{"unité NUL entouré d'espaces", `{"sku":"VIS-001","name":"Vis","unit":" \u0000 ","minThreshold":2}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/products", tt.body)

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			if repo.createCalls != 0 {
				t.Errorf("une valeur contenant U+0000 ne doit pas atteindre le dépôt (createCalls = %d)", repo.createCalls)
			}
			if len(repo.products) != 0 {
				t.Errorf("aucun produit ne doit être créé")
			}
		})
	}
}

func TestHandler_UpdateProduct_RejectsNUL(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"nom avec NUL", `{"name":"Vis\u0000inox"}`},
		{"nom NUL seul", `{"name":"\u0000"}`},
		{"nom NUL entouré d'espaces", `{"name":"   \u0000   "}`},
		{"unité avec NUL", `{"unit":"k\u0000g"}`},
		{"unité NUL seul", `{"unit":"\u0000"}`},
		{"unité NUL entouré d'espaces", `{"unit":"\r\n\u0000 "}`},
		{"nom valide et unité avec NUL", `{"name":"Vis inox","unit":"kg\u0000","minThreshold":3}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			p := repo.seed("VIS-001", "Vis", "pièce", 10)
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPatch, fmt.Sprintf("/products/%d", p.ID), tt.body)

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			if repo.updateCalls != 0 {
				t.Errorf("une valeur contenant U+0000 ne doit pas atteindre le dépôt (updateCalls = %d)", repo.updateCalls)
			}
			stored, _ := repo.Get(t.Context(), p.ID)
			if stored != p {
				t.Errorf("le produit ne doit pas être modifié : %+v", stored)
			}
		})
	}
}

// ---------- champ présent deux fois => 400 ----------

func TestHandler_CreateProduct_DuplicateField(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"sku en double (valeurs différentes)", `{"sku":"A","sku":"B","name":"Vis","unit":"pièce"}`},
		{"sku en double (même valeur)", `{"sku":"A","name":"Vis","unit":"pièce","sku":"A"}`},
		{"name en double", `{"sku":"A","name":"Vis","name":"Écrou","unit":"pièce"}`},
		{"unit en double", `{"sku":"A","name":"Vis","unit":"pièce","unit":"kg"}`},
		{"minThreshold en double", `{"sku":"A","name":"Vis","unit":"pièce","minThreshold":1,"minThreshold":2}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/products", tt.body)

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			if repo.createCalls != 0 {
				t.Errorf("un corps avec champ en double ne doit pas atteindre le dépôt (createCalls = %d)", repo.createCalls)
			}
		})
	}
}

func TestHandler_UpdateProduct_DuplicateField(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"name en double (valeurs différentes)", `{"name":"a","name":"b"}`},
		{"name en double (même valeur)", `{"name":"Vis inox","name":"Vis inox"}`},
		{"unit en double", `{"unit":"kg","minThreshold":1,"unit":"g"}`},
		{"minThreshold en double", `{"minThreshold":1,"minThreshold":2}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			p := repo.seed("VIS-001", "Vis", "pièce", 10)
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPatch, fmt.Sprintf("/products/%d", p.ID), tt.body)

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			if repo.updateCalls != 0 {
				t.Errorf("un corps avec champ en double ne doit pas atteindre le dépôt (updateCalls = %d)", repo.updateCalls)
			}
		})
	}
}

// ---------- erreur de sérialisation JSON => vrai 500 ----------

// Si la réponse ne peut pas être sérialisée (createdAt hors de [0, 9999], que
// encoding/json refuse), le handler doit répondre 500 avec un corps d'erreur
// JSON, et non un 2xx au corps vide ou tronqué.
func TestHandler_SerializationError_Returns500(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   func(id int64) string
		body   string
	}{
		{"GET /products", http.MethodGet, func(int64) string { return "/products" }, ""},
		{"GET /products/{id}", http.MethodGet, func(id int64) string { return fmt.Sprintf("/products/%d", id) }, ""},
		{"PATCH /products/{id}", http.MethodPatch, func(id int64) string { return fmt.Sprintf("/products/%d", id) }, `{"minThreshold":3}`},
	}
	for _, year := range []int{10000, -1} {
		for _, tt := range tests {
			t.Run(fmt.Sprintf("%s (année %d)", tt.name, year), func(t *testing.T) {
				repo := newFakeRepository()
				repo.seed("A-OK", "Correct", "pièce", 0)
				p := repo.seed("B-KO", "Date hors bornes", "pièce", 0)
				repo.products[repo.find(p.ID)].CreatedAt = time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
				h := newTestServer(repo)

				rec := doRequest(t, h, tt.method, tt.path(p.ID), tt.body)

				assertStatus(t, rec, http.StatusInternalServerError)
				assertErrorBody(t, rec)
			})
		}
	}
}

// ---------- minThreshold borné à 2147483647 (maximum du contrat) ----------

// Valeurs de minThreshold refusées par POST et PATCH (400, dépôt intact) :
// au-delà de l'int32, au-delà de l'int64, et notation exponentielle.
var thresholdOutOfRangeBodies = []struct {
	name, value string
}{
	{"2147483648 (int32 max + 1)", "2147483648"},
	{"4294967296", "4294967296"},
	{"9223372036854775807 (int64 max)", "9223372036854775807"},
	{"9223372036854775808 (int64 max + 1)", "9223372036854775808"},
	{"99999999999999999999", "99999999999999999999"},
	{"1e20", "1e20"},
	{"2.147483648e9", "2.147483648e9"},
}

func TestHandler_CreateProduct_ThresholdMaxAccepted(t *testing.T) {
	repo := newFakeRepository()
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodPost, "/products", `{"sku":"VIS-001","name":"Vis","unit":"pièce","minThreshold":2147483647}`)

	assertStatus(t, rec, http.StatusCreated)
	obj := decodeObject(t, rec)
	assertProductJSON(t, obj)
	if obj["minThreshold"] != float64(2147483647) {
		t.Errorf("minThreshold renvoyé = %v, attendu 2147483647", obj["minThreshold"])
	}
	// relecture via GET : valeur identique
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/products/%v", obj["id"]), "")
	assertStatus(t, rec, http.StatusOK)
	if got := decodeObject(t, rec); got["minThreshold"] != float64(2147483647) {
		t.Errorf("minThreshold relu = %v, attendu 2147483647", got["minThreshold"])
	}
}

func TestHandler_CreateProduct_ThresholdOutOfRange_Returns400(t *testing.T) {
	for _, tt := range thresholdOutOfRangeBodies {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPost, "/products",
				`{"sku":"VIS-001","name":"Vis","unit":"pièce","minThreshold":`+tt.value+`}`)

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			if repo.createCalls != 0 || len(repo.products) != 0 {
				t.Errorf("le dépôt ne doit pas être appelé (createCalls = %d, produits = %+v)", repo.createCalls, repo.products)
			}
		})
	}
}

func TestHandler_UpdateProduct_ThresholdMaxAccepted(t *testing.T) {
	repo := newFakeRepository()
	p := repo.seed("VIS-001", "Vis", "pièce", 10)
	h := newTestServer(repo)

	rec := doRequest(t, h, http.MethodPatch, fmt.Sprintf("/products/%d", p.ID), `{"minThreshold":2147483647}`)

	assertStatus(t, rec, http.StatusOK)
	obj := decodeObject(t, rec)
	assertProductJSON(t, obj)
	if obj["minThreshold"] != float64(2147483647) {
		t.Errorf("minThreshold renvoyé = %v, attendu 2147483647", obj["minThreshold"])
	}
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/products/%d", p.ID), "")
	assertStatus(t, rec, http.StatusOK)
	if got := decodeObject(t, rec); got["minThreshold"] != float64(2147483647) {
		t.Errorf("minThreshold relu = %v, attendu 2147483647", got["minThreshold"])
	}
}

func TestHandler_UpdateProduct_ThresholdOutOfRange_Returns400(t *testing.T) {
	bodies := []struct{ name, body string }{}
	for _, tt := range thresholdOutOfRangeBodies {
		bodies = append(bodies,
			struct{ name, body string }{tt.name, `{"minThreshold":` + tt.value + `}`},
			struct{ name, body string }{tt.name + " avec un nom valide", `{"name":"Vis inox","minThreshold":` + tt.value + `}`},
		)
	}
	for _, tt := range bodies {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepository()
			p := repo.seed("VIS-001", "Vis", "pièce", 10)
			h := newTestServer(repo)

			rec := doRequest(t, h, http.MethodPatch, fmt.Sprintf("/products/%d", p.ID), tt.body)

			assertStatus(t, rec, http.StatusBadRequest)
			assertErrorBody(t, rec)
			if repo.updateCalls != 0 {
				t.Errorf("le dépôt ne doit pas être appelé (updateCalls = %d)", repo.updateCalls)
			}
			// produit inchangé, y compris vu par l'API
			stored, _ := repo.Get(t.Context(), p.ID)
			if stored != p {
				t.Errorf("le produit ne doit pas être modifié : %+v", stored)
			}
			rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/products/%d", p.ID), "")
			assertStatus(t, rec, http.StatusOK)
			if got := decodeObject(t, rec); got["minThreshold"] != float64(10) || got["name"] != "Vis" {
				t.Errorf("produit relu = %v, attendu inchangé (name=Vis, minThreshold=10)", got)
			}
		})
	}
}
