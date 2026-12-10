package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/MarouaniHani/stock-management/backend/internal/movement"
	"github.com/MarouaniHani/stock-management/backend/internal/product"
)

// Clé factice : ne doit JAMAIS apparaître dans une réponse HTTP ni dans les logs.
const fakeAPIKey = "sk-test-NE-PAS-FUITER"

// Les services réels satisfont les ports de l'assistant (couche service, jamais les dépôts).
var (
	_ StockService   = (*movement.Service)(nil)
	_ ProductService = (*product.Service)(nil)
)

// ---------- faux modèle scripté ----------

// scriptedModel renvoie, dans l'ordre, les réponses (ou erreurs) prévues, et
// enregistre une copie profonde de chaque appel reçu.
type scriptedModel struct {
	mu        sync.Mutex
	steps     []scriptStep
	calls     int
	systems   []string
	tools     [][]ToolDef
	histories [][]Turn
}

type scriptStep struct {
	resp ModelResponse
	err  error
}

func newScriptedModel(steps ...scriptStep) *scriptedModel {
	return &scriptedModel{steps: steps}
}

func (m *scriptedModel) Complete(_ context.Context, system string, tools []ToolDef, history []Turn) (ModelResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.systems = append(m.systems, system)
	m.tools = append(m.tools, append([]ToolDef(nil), tools...))
	m.histories = append(m.histories, copyTurns(history))
	i := m.calls
	m.calls++
	if i >= len(m.steps) {
		return ModelResponse{}, errors.New("scriptedModel : script épuisé (appel inattendu au modèle)")
	}
	return m.steps[i].resp, m.steps[i].err
}

func (m *scriptedModel) callCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls
}

// loopingModel demande toujours un outil : la boucle ne s'arrête jamais d'elle-même.
type loopingModel struct {
	mu    sync.Mutex
	calls int
}

func (m *loopingModel) Complete(context.Context, string, []ToolDef, []Turn) (ModelResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls++
	return toolResp(toolUse("toolu_loop_"+strconv.Itoa(m.calls), "lister_stock", `{}`)), nil
}

func copyTurns(in []Turn) []Turn {
	out := make([]Turn, len(in))
	for i, t := range in {
		out[i] = Turn{Role: t.Role, Raw: t.Raw, Blocks: make([]Block, len(t.Blocks))}
		for j, b := range t.Blocks {
			nb := b
			if b.Input != nil {
				nb.Input = append(json.RawMessage(nil), b.Input...)
			}
			out[i].Blocks[j] = nb
		}
	}
	return out
}

// ---------- constructeurs de réponses ----------

func ok(resp ModelResponse) scriptStep { return scriptStep{resp: resp} }

func fail(err error) scriptStep { return scriptStep{err: err} }

func textResp(text string) ModelResponse {
	return ModelResponse{
		Turn:       Turn{Role: RoleAssistant, Blocks: []Block{{Type: BlockText, Text: text}}},
		StopReason: StopEndTurn,
	}
}

func toolUse(id, name, input string) Block {
	return Block{Type: BlockToolUse, ToolUseID: id, ToolName: name, Input: json.RawMessage(input)}
}

func toolResp(blocks ...Block) ModelResponse {
	return ModelResponse{
		Turn:       Turn{Role: RoleAssistant, Blocks: blocks},
		StopReason: StopToolUse,
	}
}

// ---------- faux services ----------

// fakeStock implémente StockService (lecture seule).
type fakeStock struct {
	mu         sync.Mutex
	levels     []movement.StockLevel
	movements  []movement.Movement // du plus récent au plus ancien, comme movement.Service.List
	err        error
	stockCalls int
	alertCalls int
	listCalls  []*int64
}

func (f *fakeStock) Stock(context.Context) ([]movement.StockLevel, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stockCalls++
	if f.err != nil {
		return nil, f.err
	}
	return append([]movement.StockLevel{}, f.levels...), nil
}

func (f *fakeStock) Alerts(context.Context) ([]movement.StockLevel, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.alertCalls++
	if f.err != nil {
		return nil, f.err
	}
	out := []movement.StockLevel{}
	for _, l := range f.levels {
		if l.BelowThreshold {
			out = append(out, l)
		}
	}
	return out, nil
}

func (f *fakeStock) List(_ context.Context, productID *int64) ([]movement.Movement, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var cp *int64
	if productID != nil {
		v := *productID
		cp = &v
	}
	f.listCalls = append(f.listCalls, cp)
	if f.err != nil {
		return nil, f.err
	}
	out := []movement.Movement{}
	for _, m := range f.movements {
		if productID == nil || m.ProductID == *productID {
			out = append(out, m)
		}
	}
	return out, nil
}

// fakeProducts implémente ProductService.
type fakeProducts struct {
	byID map[int64]product.Product
}

func (f *fakeProducts) Get(_ context.Context, id int64) (product.Product, error) {
	p, ok := f.byID[id]
	if !ok {
		return product.Product{}, product.ErrNotFound
	}
	return p, nil
}

/*
Jeu de données :
  - 1 CAB-001 « Câble RJ45 » (pièce, seuil 5)          : 12, au-dessus du seuil
  - 2 VIS-002 « Vis inox » (boîte, seuil 10)           : 3, sous le seuil
  - 3 GAN-003 « Gants de protection » (paire, seuil 0) : 0, pas d'alerte
*/
func newFixtures() (*fakeStock, *fakeProducts) {
	created := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	products := &fakeProducts{byID: map[int64]product.Product{
		1: {ID: 1, SKU: "CAB-001", Name: "Câble RJ45", Unit: "pièce", MinThreshold: 5, CreatedAt: created},
		2: {ID: 2, SKU: "VIS-002", Name: "Vis inox", Unit: "boîte", MinThreshold: 10, CreatedAt: created},
		3: {ID: 3, SKU: "GAN-003", Name: "Gants de protection", Unit: "paire", MinThreshold: 0, CreatedAt: created},
	}}
	stock := &fakeStock{
		levels: []movement.StockLevel{
			{ProductID: 1, SKU: "CAB-001", Name: "Câble RJ45", Unit: "pièce", MinThreshold: 5, Quantity: 12, BelowThreshold: false},
			{ProductID: 3, SKU: "GAN-003", Name: "Gants de protection", Unit: "paire", MinThreshold: 0, Quantity: 0, BelowThreshold: false},
			{ProductID: 2, SKU: "VIS-002", Name: "Vis inox", Unit: "boîte", MinThreshold: 10, Quantity: 3, BelowThreshold: true},
		},
		movements: []movement.Movement{
			{ID: 3, ProductID: 1, Type: movement.TypeOut, Quantity: 8, Date: time.Date(2026, 1, 12, 9, 0, 0, 0, time.UTC), Comment: "Chantier Dupont"},
			{ID: 2, ProductID: 2, Type: movement.TypeIn, Quantity: 3, Date: time.Date(2026, 1, 11, 9, 0, 0, 0, time.UTC)},
			{ID: 1, ProductID: 1, Type: movement.TypeIn, Quantity: 20, Date: time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC), Comment: "Réception fournisseur"},
		},
	}
	return stock, products
}

// userMsg / assistantMsg : raccourcis pour les messages du client.
func userMsg(c string) Message      { return Message{Role: RoleUser, Content: c} }
func assistantMsg(c string) Message { return Message{Role: RoleAssistant, Content: c} }

// toolResultFor exécute un outil via la boucle (tool_use puis réponse texte)
// et renvoie le bloc tool_result correspondant ainsi que la réponse finale.
func toolResultFor(t *testing.T, stock *fakeStock, products *fakeProducts, name, input string) (Block, Reply) {
	t.Helper()
	model := newScriptedModel(
		ok(toolResp(toolUse("toolu_1", name, input))),
		ok(textResp("Voilà.")),
	)
	reply, err := NewService(model, stock, products).Chat(context.Background(), []Message{userMsg("Question")})
	if err != nil {
		t.Fatalf("Chat : erreur inattendue %v", err)
	}
	if model.callCount() != 2 {
		t.Fatalf("modèle appelé %d fois, attendu 2", model.callCount())
	}
	results := lastToolResults(t, model.histories[1])
	if len(results) != 1 {
		t.Fatalf("%d tool_result, attendu 1", len(results))
	}
	if results[0].ToolUseID != "toolu_1" {
		t.Errorf("tool_result.ToolUseID = %q, attendu %q", results[0].ToolUseID, "toolu_1")
	}
	return results[0], reply
}

// lastToolResults vérifie que le dernier tour de l'historique est un tour
// utilisateur composé uniquement de tool_result, et renvoie ces blocs.
func lastToolResults(t *testing.T, history []Turn) []Block {
	t.Helper()
	if len(history) == 0 {
		t.Fatalf("historique vide")
	}
	last := history[len(history)-1]
	if last.Role != RoleUser {
		t.Fatalf("dernier tour : rôle %q, attendu %q (résultats d'outils)", last.Role, RoleUser)
	}
	for _, b := range last.Blocks {
		if b.Type != BlockToolResult {
			t.Fatalf("dernier tour : bloc de type %q, attendu uniquement des %q", b.Type, BlockToolResult)
		}
	}
	return last.Blocks
}
