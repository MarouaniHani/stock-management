package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/MarouaniHani/stock-management/backend/internal/movement"
)

// ---------- ports : lecture seule ----------

func TestStockService_ExposeUniquementDeLaLecture(t *testing.T) {
	typ := reflect.TypeOf((*StockService)(nil)).Elem()
	var names []string
	for i := 0; i < typ.NumMethod(); i++ {
		names = append(names, typ.Method(i).Name)
	}
	sort.Strings(names)
	want := []string{"Alerts", "List", "Stock"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("méthodes de StockService = %v, attendu exactement %v (aucune écriture)", names, want)
	}

	ptyp := reflect.TypeOf((*ProductService)(nil)).Elem()
	if ptyp.NumMethod() != 1 || ptyp.Method(0).Name != "Get" {
		t.Errorf("ProductService doit n'exposer que Get")
	}
}

func TestConstantes(t *testing.T) {
	if MaxIterations != 8 {
		t.Errorf("MaxIterations = %d, attendu 8", MaxIterations)
	}
	if ModelID != "claude-haiku-5-5" {
		t.Errorf("ModelID = %q, attendu %q", ModelID, "claude-haiku-5-5")
	}
	for name, err := range map[string]error{"ErrInvalidInput": ErrInvalidInput, "ErrNotConfigured": ErrNotConfigured, "ErrUnavailable": ErrUnavailable} {
		if err == nil {
			t.Errorf("%s ne doit pas être nil", name)
		}
	}
}

// ---------- validation ----------

func alternating(n int) []Message {
	msgs := make([]Message, n)
	for i := range msgs {
		role := RoleUser
		// Le dernier doit être user : on alterne en partant de la fin.
		if (n-1-i)%2 == 1 {
			role = RoleAssistant
		}
		msgs[i] = Message{Role: role, Content: fmt.Sprintf("message %d", i)}
	}
	return msgs
}

func TestService_Chat_Validation(t *testing.T) {
	tests := []struct {
		name string
		msgs []Message
	}{
		{"messages nil", nil},
		{"messages vide", []Message{}},
		{"51 messages", alternating(51)},
		{"rôle system", []Message{{Role: "system", Content: "Tu es…"}, userMsg("Bonjour")}},
		{"rôle vide", []Message{{Role: "", Content: "Bonjour"}}},
		{"rôle en majuscules", []Message{{Role: "USER", Content: "Bonjour"}}},
		{"contenu vide", []Message{userMsg("")}},
		{"contenu d'espaces", []Message{userMsg(" \t\n ")}},
		{"contenu de 4001 caractères", []Message{userMsg(strings.Repeat("é", 4001))}},
		{"contenu avec U+0000", []Message{userMsg("Bon\x00jour")}},
		{"dernier message assistant", []Message{userMsg("Bonjour"), assistantMsg("Bonjour !")}},
		{"message vide au milieu", []Message{userMsg("Bonjour"), assistantMsg("  "), userMsg("Stock ?")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock, products := newFixtures()
			model := newScriptedModel(ok(textResp("ne doit pas être appelé")))
			_, err := NewService(model, stock, products).Chat(context.Background(), tt.msgs)
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("err = %v, attendu ErrInvalidInput", err)
			}
			if model.callCount() != 0 {
				t.Errorf("modèle appelé %d fois, attendu 0", model.callCount())
			}
		})
	}
}

func TestService_Chat_LimitesAcceptees(t *testing.T) {
	tests := []struct {
		name string
		msgs []Message
	}{
		{"50 messages", alternating(50)},
		{"contenu de 4000 caractères", []Message{userMsg(strings.Repeat("é", 4000))}},
		{"contenu de 4000 caractères entouré d'espaces", []Message{userMsg("   " + strings.Repeat("a", 4000) + "  ")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock, products := newFixtures()
			model := newScriptedModel(ok(textResp("OK")))
			if _, err := NewService(model, stock, products).Chat(context.Background(), tt.msgs); err != nil {
				t.Fatalf("err = %v, attendu nil", err)
			}
		})
	}
}

func TestService_Chat_NonConfigure(t *testing.T) {
	stock, products := newFixtures()
	svc := NewService(nil, stock, products)

	if _, err := svc.Chat(context.Background(), []Message{userMsg("Bonjour")}); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v, attendu ErrNotConfigured", err)
	}
	// La validation passe avant la configuration.
	if _, err := svc.Chat(context.Background(), []Message{}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("entrée invalide sans modèle : err = %v, attendu ErrInvalidInput", err)
	}
}

func TestService_Chat_ErreurDuModele(t *testing.T) {
	stock, products := newFixtures()
	model := newScriptedModel(fail(errors.New("anthropic: 500 boom " + fakeAPIKey)))
	_, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Bonjour")})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, attendu ErrUnavailable", err)
	}
}

func TestService_Chat_ErreurDuModeleApresUnOutil(t *testing.T) {
	stock, products := newFixtures()
	model := newScriptedModel(
		ok(toolResp(toolUse("toolu_1", "lister_stock", `{}`))),
		fail(errors.New("connexion perdue")),
	)
	_, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Stock ?")})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, attendu ErrUnavailable", err)
	}
}

// ---------- boucle ----------

func TestService_Chat_ReponseDirecte(t *testing.T) {
	stock, products := newFixtures()
	model := newScriptedModel(ok(textResp("Bonjour ! Que puis-je faire pour vous ?")))

	reply, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Bonjour")})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if reply.Reply != "Bonjour ! Que puis-je faire pour vous ?" {
		t.Errorf("Reply = %q", reply.Reply)
	}
	if reply.Proposals == nil || len(reply.Proposals) != 0 {
		t.Errorf("Proposals = %#v, attendu une liste vide non nil", reply.Proposals)
	}
	if model.callCount() != 1 {
		t.Errorf("modèle appelé %d fois, attendu 1", model.callCount())
	}
}

func TestService_Chat_SystemEtOutilsTransmis(t *testing.T) {
	stock, products := newFixtures()
	model := newScriptedModel(ok(textResp("OK")))
	if _, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Bonjour")}); err != nil {
		t.Fatalf("err = %v", err)
	}
	if strings.TrimSpace(model.systems[0]) == "" {
		t.Errorf("prompt système vide")
	}
	var names []string
	for _, td := range model.tools[0] {
		names = append(names, td.Name)
		if strings.TrimSpace(td.Description) == "" {
			t.Errorf("outil %q sans description", td.Name)
		}
		if td.InputSchema == nil || td.InputSchema["type"] != "object" {
			t.Errorf("outil %q : InputSchema doit être un objet JSON Schema de type \"object\" : %v", td.Name, td.InputSchema)
		}
	}
	sort.Strings(names)
	want := []string{"chercher_produit", "historique_produit", "lister_stock", "proposer_mouvement", "voir_alertes"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("outils = %v, attendu %v", names, want)
	}
}

func TestService_Chat_HistoriqueTransmisDansLOrdre(t *testing.T) {
	stock, products := newFixtures()
	model := newScriptedModel(ok(textResp("Il en reste 12.")))
	msgs := []Message{
		userMsg("Bonjour"),
		assistantMsg("Bonjour, que voulez-vous savoir ?"),
		userMsg("Combien de câbles ?"),
	}
	if _, err := NewService(model, stock, products).Chat(context.Background(), msgs); err != nil {
		t.Fatalf("err = %v", err)
	}
	h := model.histories[0]
	if len(h) != len(msgs) {
		t.Fatalf("historique de %d tours, attendu %d : %#v", len(h), len(msgs), h)
	}
	for i, m := range msgs {
		if h[i].Role != m.Role {
			t.Errorf("tour %d : rôle %q, attendu %q", i, h[i].Role, m.Role)
		}
		if len(h[i].Blocks) != 1 || h[i].Blocks[0].Type != BlockText || h[i].Blocks[0].Text != m.Content {
			t.Errorf("tour %d : blocs %#v, attendu un seul bloc texte %q", i, h[i].Blocks, m.Content)
		}
	}
}

func TestService_Chat_OutilPuisTexte(t *testing.T) {
	stock, products := newFixtures()
	assistantTurn := toolResp(
		Block{Type: BlockText, Text: "Je regarde le stock."},
		toolUse("toolu_1", "lister_stock", `{}`),
	)
	model := newScriptedModel(ok(assistantTurn), ok(textResp("Vous avez 12 câbles.")))

	reply, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Stock ?")})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if reply.Reply != "Vous avez 12 câbles." {
		t.Errorf("Reply = %q, attendu le texte de la dernière réponse", reply.Reply)
	}
	if model.callCount() != 2 {
		t.Fatalf("modèle appelé %d fois, attendu 2", model.callCount())
	}
	h := model.histories[1]
	if len(h) != 3 {
		t.Fatalf("2e appel : %d tours, attendu 3 (user, assistant, résultats)", len(h))
	}
	if h[0].Role != RoleUser || h[0].Blocks[0].Text != "Stock ?" {
		t.Errorf("tour 0 = %#v", h[0])
	}
	if h[1].Role != RoleAssistant || !reflect.DeepEqual(h[1].Blocks, assistantTurn.Turn.Blocks) {
		t.Errorf("tour 1 : le tour assistant doit être renvoyé tel quel ; reçu %#v", h[1])
	}
	results := lastToolResults(t, h)
	if len(results) != 1 || results[0].ToolUseID != "toolu_1" || results[0].IsError {
		t.Errorf("résultats = %#v, attendu un tool_result réussi pour toolu_1", results)
	}
	if stock.stockCalls == 0 {
		t.Errorf("lister_stock doit appeler StockService.Stock")
	}
}

func TestService_Chat_RawDuTourAssistantConserve(t *testing.T) {
	stock, products := newFixtures()
	first := toolResp(toolUse("toolu_1", "lister_stock", `{}`))
	first.Turn.Raw = "opaque-adaptateur"
	model := newScriptedModel(ok(first), ok(textResp("OK")))
	if _, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Stock ?")}); err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := model.histories[1][1].Raw; got != "opaque-adaptateur" {
		t.Errorf("Raw du tour assistant = %v, attendu conservé tel quel", got)
	}
}

func TestService_Chat_PlusieursOutilsDansUnTour(t *testing.T) {
	stock, products := newFixtures()
	model := newScriptedModel(
		ok(toolResp(
			toolUse("toolu_a", "voir_alertes", `{}`),
			toolUse("toolu_b", "outil_inexistant", `{}`),
			toolUse("toolu_c", "lister_stock", `{}`),
		)),
		ok(textResp("Synthèse.")),
	)
	reply, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Point complet ?")})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if reply.Reply != "Synthèse." {
		t.Errorf("Reply = %q", reply.Reply)
	}
	h := model.histories[1]
	if len(h) != 3 {
		t.Fatalf("2e appel : %d tours, attendu 3 (un SEUL tour de résultats)", len(h))
	}
	results := lastToolResults(t, h)
	if len(results) != 3 {
		t.Fatalf("%d tool_result, attendu 3", len(results))
	}
	for i, id := range []string{"toolu_a", "toolu_b", "toolu_c"} {
		if results[i].ToolUseID != id {
			t.Errorf("résultat %d : ToolUseID %q, attendu %q (ordre des tool_use)", i, results[i].ToolUseID, id)
		}
	}
	if results[0].IsError || results[2].IsError {
		t.Errorf("voir_alertes et lister_stock doivent réussir : %#v", results)
	}
	if !results[1].IsError {
		t.Errorf("outil inconnu : IsError attendu")
	}
}

func TestService_Chat_MaxIterationsDepasse(t *testing.T) {
	stock, products := newFixtures()
	model := &loopingModel{}
	_, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Boucle")})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, attendu ErrUnavailable", err)
	}
	if model.calls != MaxIterations {
		t.Errorf("modèle appelé %d fois, attendu exactement MaxIterations (%d)", model.calls, MaxIterations)
	}
}

func TestService_Chat_DerniereIterationAutorisee(t *testing.T) {
	stock, products := newFixtures()
	var steps []scriptStep
	for i := 1; i < MaxIterations; i++ {
		steps = append(steps, ok(toolResp(toolUse(fmt.Sprintf("toolu_%d", i), "lister_stock", `{}`))))
	}
	steps = append(steps, ok(textResp("Enfin.")))
	model := newScriptedModel(steps...)
	reply, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Long")})
	if err != nil {
		t.Fatalf("err = %v, attendu nil (réponse au %de appel)", err, MaxIterations)
	}
	if reply.Reply != "Enfin." {
		t.Errorf("Reply = %q", reply.Reply)
	}
}

func TestService_Chat_Refus(t *testing.T) {
	tests := []struct {
		name  string
		steps []scriptStep
	}{
		{"refus direct sans texte", []scriptStep{ok(ModelResponse{Turn: Turn{Role: RoleAssistant}, StopReason: StopRefusal})}},
		{"refus après une proposition", []scriptStep{
			ok(toolResp(toolUse("toolu_1", "proposer_mouvement", `{"productId":1,"type":"in","quantite":5}`))),
			ok(ModelResponse{Turn: Turn{Role: RoleAssistant}, StopReason: StopRefusal}),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock, products := newFixtures()
			reply, err := NewService(newScriptedModel(tt.steps...), stock, products).Chat(context.Background(), []Message{userMsg("…")})
			if err != nil {
				t.Fatalf("err = %v, attendu nil (refus = réponse 200)", err)
			}
			if strings.TrimSpace(reply.Reply) == "" {
				t.Errorf("Reply vide, attendu un message poli en français")
			}
			if reply.Proposals == nil || len(reply.Proposals) != 0 {
				t.Errorf("Proposals = %#v, attendu une liste vide non nil", reply.Proposals)
			}
		})
	}
}

// ---------- outils ----------

func TestOutil_ListerStock(t *testing.T) {
	stock, products := newFixtures()
	res, _ := toolResultFor(t, stock, products, "lister_stock", `{}`)
	if res.IsError {
		t.Fatalf("IsError inattendu : %s", res.Content)
	}
	for _, s := range []string{"CAB-001", "Câble RJ45", "VIS-002", "GAN-003", "12"} {
		if !strings.Contains(res.Content, s) {
			t.Errorf("contenu %q : %q attendu", res.Content, s)
		}
	}
	if stock.stockCalls != 1 {
		t.Errorf("Stock appelé %d fois, attendu 1", stock.stockCalls)
	}
}

func TestOutil_VoirAlertes(t *testing.T) {
	stock, products := newFixtures()
	res, _ := toolResultFor(t, stock, products, "voir_alertes", `{}`)
	if res.IsError {
		t.Fatalf("IsError inattendu : %s", res.Content)
	}
	if !strings.Contains(res.Content, "VIS-002") {
		t.Errorf("contenu %q : VIS-002 (sous le seuil) attendu", res.Content)
	}
	for _, s := range []string{"CAB-001", "GAN-003"} {
		if strings.Contains(res.Content, s) {
			t.Errorf("contenu %q : %s n'est pas en alerte", res.Content, s)
		}
	}
	if stock.alertCalls != 1 {
		t.Errorf("Alerts appelé %d fois, attendu 1", stock.alertCalls)
	}
}

func TestOutil_ChercherProduit(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []string
		notWant []string
	}{
		{"par nom, casse ignorée", `{"requete":"câble"}`, []string{"CAB-001", "12"}, []string{"VIS-002", "GAN-003"}},
		{"par SKU, casse ignorée", `{"requete":"vis-0"}`, []string{"VIS-002"}, []string{"CAB-001", "GAN-003"}},
		{"plusieurs résultats", `{"requete":"-00"}`, []string{"CAB-001", "VIS-002", "GAN-003"}, nil},
		{"aucun résultat", `{"requete":"perceuse"}`, nil, []string{"CAB-001", "VIS-002", "GAN-003"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock, products := newFixtures()
			res, _ := toolResultFor(t, stock, products, "chercher_produit", tt.input)
			if res.IsError {
				t.Fatalf("IsError inattendu : %s", res.Content)
			}
			for _, s := range tt.want {
				if !strings.Contains(res.Content, s) {
					t.Errorf("contenu %q : %q attendu", res.Content, s)
				}
			}
			for _, s := range tt.notWant {
				if strings.Contains(res.Content, s) {
					t.Errorf("contenu %q : %q inattendu", res.Content, s)
				}
			}
		})
	}
}

func TestOutil_ChercherProduit_Erreurs(t *testing.T) {
	for _, input := range []string{`{"requete":""}`, `{"requete":"   "}`, `{}`, `{"requete":42}`, `pas du json`} {
		t.Run(input, func(t *testing.T) {
			stock, products := newFixtures()
			res, _ := toolResultFor(t, stock, products, "chercher_produit", input)
			if !res.IsError {
				t.Errorf("IsError attendu ; contenu = %q", res.Content)
			}
			if strings.TrimSpace(res.Content) == "" {
				t.Errorf("un tool_result en erreur doit expliquer l'erreur au modèle")
			}
		})
	}
}

// manyMovements crée n mouvements du produit 1, du plus récent (R001#) au plus ancien.
func manyMovements(n int) []movement.Movement {
	base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	out := make([]movement.Movement, n)
	for i := range out {
		out[i] = movement.Movement{
			ID: int64(n - i), ProductID: 1, Type: movement.TypeIn, Quantity: 1,
			Date: base.Add(-time.Duration(i) * time.Hour), Comment: fmt.Sprintf("R%03d#", i+1),
		}
	}
	return out
}

func TestOutil_HistoriqueProduit(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		total     int
		wantCount int
	}{
		{"limite par défaut 20", `{"productId":1}`, 30, 20},
		{"limite explicite 5", `{"productId":1,"limite":5}`, 30, 5},
		{"limite plafonnée à 100", `{"productId":1,"limite":500}`, 120, 100},
		{"moins de mouvements que la limite", `{"productId":1,"limite":50}`, 7, 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock, products := newFixtures()
			stock.movements = manyMovements(tt.total)
			res, _ := toolResultFor(t, stock, products, "historique_produit", tt.input)
			if res.IsError {
				t.Fatalf("IsError inattendu : %s", res.Content)
			}
			if got := strings.Count(res.Content, "#"); got != tt.wantCount {
				t.Errorf("%d mouvements dans le résultat, attendu %d", got, tt.wantCount)
			}
			if !strings.Contains(res.Content, "R001#") {
				t.Errorf("le mouvement le plus récent (R001#) doit figurer : %q", res.Content)
			}
			if tt.wantCount < tt.total && strings.Contains(res.Content, fmt.Sprintf("R%03d#", tt.wantCount+1)) {
				t.Errorf("les mouvements au-delà de la limite ne doivent pas figurer")
			}
			if len(stock.listCalls) != 1 || stock.listCalls[0] == nil || *stock.listCalls[0] != 1 {
				t.Errorf("List doit être appelé une fois avec productId=1 ; appels = %v", stock.listCalls)
			}
		})
	}
}

func TestOutil_HistoriqueProduit_ContenuDesMouvements(t *testing.T) {
	stock, products := newFixtures()
	res, _ := toolResultFor(t, stock, products, "historique_produit", `{"productId":1}`)
	if res.IsError {
		t.Fatalf("IsError inattendu : %s", res.Content)
	}
	for _, s := range []string{"Chantier Dupont", "Réception fournisseur", "20", "8"} {
		if !strings.Contains(res.Content, s) {
			t.Errorf("contenu %q : %q attendu", res.Content, s)
		}
	}
}

func TestOutil_HistoriqueProduit_Erreurs(t *testing.T) {
	for _, input := range []string{`{"productId":999}`, `{}`, `{"productId":"1"}`, `{"productId":1.5}`, `{`} {
		t.Run(input, func(t *testing.T) {
			stock, products := newFixtures()
			res, _ := toolResultFor(t, stock, products, "historique_produit", input)
			if !res.IsError {
				t.Errorf("IsError attendu ; contenu = %q", res.Content)
			}
		})
	}
}

func TestOutil_ProposerMouvement_Succes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Proposal
	}{
		{
			name:  "entrée avec commentaire (espaces retirés)",
			input: `{"productId":2,"type":"in","quantite":50,"commentaire":"  Réception fournisseur  "}`,
			want: Proposal{ProductID: 2, SKU: "VIS-002", Name: "Vis inox", Unit: "boîte", Type: movement.TypeIn,
				Quantity: 50, Comment: "Réception fournisseur", CurrentStock: 3},
		},
		{
			name:  "sortie égale au stock, sans commentaire",
			input: `{"productId":1,"type":"out","quantite":12}`,
			want: Proposal{ProductID: 1, SKU: "CAB-001", Name: "Câble RJ45", Unit: "pièce", Type: movement.TypeOut,
				Quantity: 12, CurrentStock: 12},
		},
		{
			name:  "quantité maximale",
			input: `{"productId":3,"type":"in","quantite":1000000000}`,
			want: Proposal{ProductID: 3, SKU: "GAN-003", Name: "Gants de protection", Unit: "paire", Type: movement.TypeIn,
				Quantity: 1_000_000_000, CurrentStock: 0},
		},
		{
			name:  "commentaire de 500 caractères",
			input: `{"productId":1,"type":"in","quantite":1,"commentaire":"` + strings.Repeat("é", 500) + `"}`,
			want: Proposal{ProductID: 1, SKU: "CAB-001", Name: "Câble RJ45", Unit: "pièce", Type: movement.TypeIn,
				Quantity: 1, Comment: strings.Repeat("é", 500), CurrentStock: 12},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock, products := newFixtures()
			before, _ := stock.Stock(context.Background())
			stock.stockCalls = 0
			res, reply := toolResultFor(t, stock, products, "proposer_mouvement", tt.input)
			if res.IsError {
				t.Fatalf("IsError inattendu : %s", res.Content)
			}
			if strings.TrimSpace(res.Content) == "" {
				t.Errorf("tool_result de succès vide")
			}
			if len(reply.Proposals) != 1 {
				t.Fatalf("Proposals = %#v, attendu 1 proposition", reply.Proposals)
			}
			if reply.Proposals[0] != tt.want {
				t.Errorf("proposition = %#v\nattendu      %#v", reply.Proposals[0], tt.want)
			}
			// Rien n'est créé : le stock reste identique.
			after, _ := stock.Stock(context.Background())
			if !reflect.DeepEqual(before, after) {
				t.Errorf("le stock a changé : une proposition ne doit rien enregistrer")
			}
		})
	}
}

func TestOutil_ProposerMouvement_Erreurs(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantContent string // sous-chaîne attendue dans le message d'erreur (vide = pas de contrôle)
	}{
		{"produit inconnu", `{"productId":999,"type":"in","quantite":1}`, ""},
		{"type invalide", `{"productId":1,"type":"transfert","quantite":1}`, ""},
		{"type absent", `{"productId":1,"quantite":1}`, ""},
		{"quantité 0", `{"productId":1,"type":"in","quantite":0}`, ""},
		{"quantité négative", `{"productId":1,"type":"in","quantite":-3}`, ""},
		{"quantité trop grande", `{"productId":1,"type":"in","quantite":1000000001}`, ""},
		{"quantité décimale", `{"productId":1,"type":"in","quantite":1.5}`, ""},
		{"quantité absente", `{"productId":1,"type":"in"}`, ""},
		{"productId absent", `{"type":"in","quantite":1}`, ""},
		{"commentaire de 501 caractères", `{"productId":1,"type":"in","quantite":1,"commentaire":"` + strings.Repeat("é", 501) + `"}`, ""},
		{"sortie supérieure au stock", `{"productId":1,"type":"out","quantite":13}`, "12"},
		{"sortie sur stock nul", `{"productId":3,"type":"out","quantite":1}`, "0"},
		{"JSON invalide", `{"productId":`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock, products := newFixtures()
			res, reply := toolResultFor(t, stock, products, "proposer_mouvement", tt.input)
			if !res.IsError {
				t.Errorf("IsError attendu ; contenu = %q", res.Content)
			}
			if tt.wantContent != "" && !strings.Contains(res.Content, tt.wantContent) {
				t.Errorf("contenu %q : le stock disponible (%s) doit être mentionné", res.Content, tt.wantContent)
			}
			if reply.Proposals == nil || len(reply.Proposals) != 0 {
				t.Errorf("Proposals = %#v, attendu une liste vide non nil", reply.Proposals)
			}
		})
	}
}

func TestOutil_ProposerMouvement_PlusieursPropositions(t *testing.T) {
	stock, products := newFixtures()
	model := newScriptedModel(
		ok(toolResp(
			toolUse("toolu_1", "proposer_mouvement", `{"productId":2,"type":"in","quantite":20}`),
			toolUse("toolu_2", "proposer_mouvement", `{"productId":1,"type":"out","quantite":99}`),
			toolUse("toolu_3", "proposer_mouvement", `{"productId":1,"type":"out","quantite":2,"commentaire":"Chantier"}`),
		)),
		ok(textResp("Deux propositions à confirmer.")),
	)
	reply, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Fais le nécessaire")})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(reply.Proposals) != 2 {
		t.Fatalf("Proposals = %#v, attendu 2 (la sortie de 99 est refusée)", reply.Proposals)
	}
	if reply.Proposals[0].ProductID != 2 || reply.Proposals[1].ProductID != 1 || reply.Proposals[1].Comment != "Chantier" {
		t.Errorf("propositions dans le désordre ou incorrectes : %#v", reply.Proposals)
	}
	results := lastToolResults(t, model.histories[1])
	if len(results) != 3 || results[0].IsError || !results[1].IsError || results[2].IsError {
		t.Errorf("résultats = %#v, attendu succès / erreur / succès", results)
	}
}

func TestOutil_EntreeJSONInvalideOuOutilInconnu(t *testing.T) {
	tests := []struct{ name, tool, input string }{
		{"outil inconnu", "supprimer_produit", `{"productId":1}`},
		{"JSON invalide", "lister_stock", `{pas du json`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock, products := newFixtures()
			res, reply := toolResultFor(t, stock, products, tt.tool, tt.input)
			if !res.IsError {
				t.Errorf("IsError attendu ; contenu = %q", res.Content)
			}
			if reply.Reply != "Voilà." {
				t.Errorf("la conversation doit continuer normalement ; Reply = %q", reply.Reply)
			}
		})
	}
}

func TestOutil_ProposalJSON(t *testing.T) {
	p := Proposal{ProductID: 1, SKU: "CAB-001", Name: "Câble RJ45", Unit: "pièce", Type: movement.TypeOut, Quantity: 2, CurrentStock: 12}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	_ = json.Unmarshal(b, &obj)
	for _, k := range []string{"productId", "sku", "name", "unit", "type", "quantity", "currentStock"} {
		if _, ok := obj[k]; !ok {
			t.Errorf("champ %q absent : %s", k, b)
		}
	}
	if _, ok := obj["comment"]; ok {
		t.Errorf("comment doit être absent quand il est vide : %s", b)
	}
}

// ---------- longueur de la réponse (AssistantChatResponse.reply, maxLength 4000) ----------

const maxReplyRunes = 4000

// assertTruncated vérifie qu'une réponse trop longue est tronquée à exactement
// 4000 runes, se termine par « … » (U+2026) et reprend les 3999 premières runes
// de l'original, en UTF-8 valide.
func assertTruncated(t *testing.T, got, original string) {
	t.Helper()
	if !utf8.ValidString(got) {
		t.Fatalf("Reply n'est pas de l'UTF-8 valide")
	}
	if n := utf8.RuneCountInString(got); n != maxReplyRunes {
		t.Errorf("Reply : %d runes, attendu exactement %d (« … » compris)", n, maxReplyRunes)
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("Reply doit se terminer par « … » (U+2026), fin = %q", lastRunes(got, 5))
	}
	if strings.HasSuffix(got, "……") || strings.HasSuffix(got, "...…") {
		t.Errorf("Reply doit se terminer par un seul « … », fin = %q", lastRunes(got, 5))
	}
	want := string([]rune(original)[:maxReplyRunes-1])
	if prefix := string([]rune(got)[:min(len([]rune(got)), maxReplyRunes-1)]); prefix != want {
		t.Errorf("les %d premières runes de Reply doivent être celles de l'original", maxReplyRunes-1)
	}
}

func lastRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[len(r)-n:])
}

func TestService_Chat_TroncatureDeLaReponse(t *testing.T) {
	exact := strings.Repeat("a", maxReplyRunes)
	tests := []struct {
		name     string
		original string
		stop     StopReason
		wantSame bool // true : la réponse doit rester inchangée
	}{
		{"exactement 4000 runes : inchangée", exact, StopEndTurn, true},
		{"exactement 4000 runes multi-octets : inchangée", strings.Repeat("é", maxReplyRunes), StopEndTurn, true},
		{"4001 runes : tronquée", strings.Repeat("a", maxReplyRunes+1), StopEndTurn, false},
		{"5000 « é » : tronquée en runes, pas en octets", strings.Repeat("é", 5000), StopEndTurn, false},
		{"4500 emojis : tronquée en runes, UTF-8 valide", strings.Repeat("📦", 4500), StopEndTurn, false},
		{"texte mêlé de 6000 runes", strings.Repeat("Stock é📦 ", 750), StopEndTurn, false},
		{"réponse coupée par max_tokens et trop longue : tronquée aussi", strings.Repeat("b", 4200), StopMaxTokens, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock, products := newFixtures()
			resp := textResp(tt.original)
			resp.StopReason = tt.stop
			model := newScriptedModel(ok(resp))

			reply, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Raconte")})
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if tt.wantSame {
				if reply.Reply != tt.original {
					t.Errorf("Reply modifiée (%d runes), attendu inchangée (%d runes)",
						utf8.RuneCountInString(reply.Reply), utf8.RuneCountInString(tt.original))
				}
				return
			}
			assertTruncated(t, reply.Reply, strings.TrimSpace(tt.original))
		})
	}
}

// ---------- prompt système : concision ----------

func TestService_Chat_PromptSystemeDemandeDesReponsesCourtes(t *testing.T) {
	stock, products := newFixtures()
	model := newScriptedModel(ok(textResp("OK")))
	if _, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Bonjour")}); err != nil {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(strings.ToLower(model.systems[0]), "quelques phrases") {
		t.Errorf("le prompt système doit demander des réponses de « quelques phrases » :\n%s", model.systems[0])
	}
}

// ---------- arrêt sur max_tokens ----------

func maxTokensResp(blocks ...Block) ModelResponse {
	return ModelResponse{Turn: Turn{Role: RoleAssistant, Blocks: blocks}, StopReason: StopMaxTokens}
}

func TestService_Chat_MaxTokens_AucunOutilExecute(t *testing.T) {
	tests := []struct {
		name      string
		blocks    []Block
		wantReply string // "" : ErrUnavailable attendu
	}{
		{
			name: "texte puis tool_use tronqué : le texte est renvoyé",
			blocks: []Block{
				{Type: BlockText, Text: "Je prépare la sortie."},
				toolUse("toolu_mt_1", "proposer_mouvement", `{"productId":1,"type":"out","quantite":2}`),
				toolUse("toolu_mt_2", "lister_stock", `{}`),
			},
			wantReply: "Je prépare la sortie.",
		},
		{
			name: "tool_use seul : ErrUnavailable",
			blocks: []Block{
				toolUse("toolu_mt_3", "proposer_mouvement", `{"productId":1,"type":"out","quantite":2}`),
				toolUse("toolu_mt_4", "voir_alertes", `{}`),
			},
		},
		{
			name: "tool_use à l'entrée incomplète : ErrUnavailable",
			blocks: []Block{
				toolUse("toolu_mt_5", "historique_produit", `{"productId":`),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock, products := newFixtures()
			model := newScriptedModel(ok(maxTokensResp(tt.blocks...)), ok(textResp("ne doit pas être appelé")))

			reply, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Sors 2 câbles")})

			if tt.wantReply == "" {
				if !errors.Is(err, ErrUnavailable) {
					t.Fatalf("err = %v, attendu ErrUnavailable", err)
				}
			} else {
				if err != nil {
					t.Fatalf("err = %v", err)
				}
				if reply.Reply != tt.wantReply {
					t.Errorf("Reply = %q, attendu %q", reply.Reply, tt.wantReply)
				}
				if reply.Proposals == nil || len(reply.Proposals) != 0 {
					t.Errorf("Proposals = %#v, attendu une liste vide (aucun outil exécuté)", reply.Proposals)
				}
			}
			if model.callCount() != 1 {
				t.Errorf("modèle appelé %d fois, attendu 1 (pas de relance après max_tokens)", model.callCount())
			}
			if stock.stockCalls != 0 || stock.alertCalls != 0 || len(stock.listCalls) != 0 {
				t.Errorf("outils exécutés après max_tokens : Stock=%d Alerts=%d List=%d, attendu 0",
					stock.stockCalls, stock.alertCalls, len(stock.listCalls))
			}
		})
	}
}

// Les propositions des tours précédents (outils terminés normalement) sont
// conservées ; seul le tool_use du tour coupé par max_tokens est ignoré.
func TestService_Chat_MaxTokens_ConserveLesPropositionsPrecedentes(t *testing.T) {
	stock, products := newFixtures()
	model := newScriptedModel(
		ok(toolResp(toolUse("toolu_p1", "proposer_mouvement", `{"productId":1,"type":"out","quantite":2}`))),
		ok(maxTokensResp(
			Block{Type: BlockText, Text: "Voici la proposition."},
			toolUse("toolu_p2", "proposer_mouvement", `{"productId":2,"type":"in","quantite":5}`),
		)),
	)
	reply, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Sors 2 câbles")})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(reply.Proposals) != 1 || reply.Proposals[0].ProductID != 1 {
		t.Errorf("Proposals = %#v, attendu uniquement la proposition du produit 1", reply.Proposals)
	}
	if reply.Reply != "Voici la proposition." {
		t.Errorf("Reply = %q", reply.Reply)
	}
}
