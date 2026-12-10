package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Ces tests n'appellent JAMAIS l'API Anthropic réelle : toutes les requêtes
// partent vers un httptest.Server local, avec une clé factice.

type capturedRequest struct {
	Path   string
	Header http.Header
	Body   map[string]any
}

// fakeAnthropic répond sur POST /v1/messages avec les réponses prévues (dans l'ordre).
type fakeAnthropic struct {
	mu        sync.Mutex
	responses []fakeHTTPResponse
	requests  []capturedRequest
}

type fakeHTTPResponse struct {
	status int
	body   string
}

func newFakeAnthropic(t *testing.T, responses ...fakeHTTPResponse) (*fakeAnthropic, *httptest.Server) {
	t.Helper()
	// Aucune configuration de l'environnement ne doit interférer (ni fuir).
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "")
	t.Setenv("ANTHROPIC_BASE_URL", "")
	f := &fakeAnthropic{responses: responses}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		f.mu.Lock()
		f.requests = append(f.requests, capturedRequest{Path: r.URL.Path, Header: r.Header.Clone(), Body: body})
		i := len(f.requests) - 1
		f.mu.Unlock()

		if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
			http.Error(w, `{"type":"error","error":{"type":"not_found_error","message":"chemin inattendu"}}`, http.StatusNotFound)
			return
		}
		if i >= len(f.responses) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"script épuisé"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.responses[i].status)
		_, _ = w.Write([]byte(f.responses[i].body))
	}))
	t.Cleanup(srv.Close)
	return f, srv
}

func newTestAnthropicModel(srv *httptest.Server) ChatModel {
	return NewAnthropicModel(fakeAPIKey, option.WithBaseURL(srv.URL), option.WithMaxRetries(0))
}

const toolUseResponseJSON = `{
  "id": "msg_test_1",
  "type": "message",
  "role": "assistant",
  "model": "claude-haiku-5-5",
  "content": [
    {"type": "text", "text": "Je regarde le stock."},
    {"type": "tool_use", "id": "toolu_01", "name": "proposer_mouvement", "input": {"productId": 1, "type": "out", "quantite": 3}}
  ],
  "stop_reason": "tool_use",
  "stop_sequence": null,
  "usage": {"input_tokens": 10, "output_tokens": 5}
}`

const listerStockResponseJSON = `{
  "id": "msg_test_2",
  "type": "message",
  "role": "assistant",
  "model": "claude-haiku-5-5",
  "content": [
    {"type": "tool_use", "id": "toolu_02", "name": "lister_stock", "input": {}}
  ],
  "stop_reason": "tool_use",
  "stop_sequence": null,
  "usage": {"input_tokens": 10, "output_tokens": 5}
}`

const endTurnResponseJSON = `{
  "id": "msg_test_3",
  "type": "message",
  "role": "assistant",
  "model": "claude-haiku-5-5",
  "content": [{"type": "text", "text": "Il reste 12 câbles RJ45."}],
  "stop_reason": "end_turn",
  "stop_sequence": null,
  "usage": {"input_tokens": 20, "output_tokens": 8}
}`

func TestAnthropicModel_ConversionDeLaReponse(t *testing.T) {
	fake, srv := newFakeAnthropic(t, fakeHTTPResponse{200, toolUseResponseJSON})
	model := newTestAnthropicModel(srv)

	tools := []ToolDef{{
		Name:        "proposer_mouvement",
		Description: "Propose un mouvement",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"productId": map[string]any{"type": "integer"}}},
	}}
	history := []Turn{{Role: RoleUser, Blocks: []Block{{Type: BlockText, Text: "Sors 3 câbles"}}}}

	resp, err := model.Complete(context.Background(), "Consigne système de test", tools, history)
	if err != nil {
		t.Fatalf("Complete : %v", err)
	}
	if resp.StopReason != StopToolUse {
		t.Errorf("StopReason = %q, attendu %q", resp.StopReason, StopToolUse)
	}
	if resp.Turn.Role != RoleAssistant {
		t.Errorf("Turn.Role = %q, attendu %q", resp.Turn.Role, RoleAssistant)
	}
	if len(resp.Turn.Blocks) != 2 {
		t.Fatalf("Blocks = %#v, attendu 2 blocs", resp.Turn.Blocks)
	}
	if b := resp.Turn.Blocks[0]; b.Type != BlockText || b.Text != "Je regarde le stock." {
		t.Errorf("bloc 0 = %#v", b)
	}
	b := resp.Turn.Blocks[1]
	if b.Type != BlockToolUse || b.ToolUseID != "toolu_01" || b.ToolName != "proposer_mouvement" {
		t.Errorf("bloc 1 = %#v", b)
	}
	var gotInput, wantInput any
	if err := json.Unmarshal(b.Input, &gotInput); err != nil {
		t.Fatalf("Input non JSON : %q", b.Input)
	}
	_ = json.Unmarshal([]byte(`{"productId": 1, "type": "out", "quantite": 3}`), &wantInput)
	if !reflect.DeepEqual(gotInput, wantInput) {
		t.Errorf("Input = %s, attendu l'entrée brute du tool_use", b.Input)
	}

	// Requête envoyée.
	if len(fake.requests) != 1 {
		t.Fatalf("%d requêtes reçues, attendu 1", len(fake.requests))
	}
	req := fake.requests[0]
	if req.Path != "/v1/messages" {
		t.Errorf("chemin = %q", req.Path)
	}
	if got := req.Header.Get("X-Api-Key"); got != fakeAPIKey {
		t.Errorf("x-api-key = %q, attendu la clé fournie", got)
	}
	if req.Body["model"] != ModelID {
		t.Errorf("model = %v, attendu %q", req.Body["model"], ModelID)
	}
	if mt, _ := req.Body["max_tokens"].(float64); mt != 1024 {
		t.Errorf("max_tokens = %v, attendu 1024 (réponses courtes)", req.Body["max_tokens"])
	}
	oc, _ := req.Body["output_config"].(map[string]any)
	if oc == nil || oc["effort"] != "low" {
		t.Errorf("output_config = %v, attendu effort = \"low\"", req.Body["output_config"])
	}
	if raw, _ := json.Marshal(req.Body["system"]); !strings.Contains(string(raw), "Consigne système de test") {
		t.Errorf("system = %s, attendu la consigne fournie", raw)
	}
	if raw, _ := json.Marshal(req.Body["messages"]); !strings.Contains(string(raw), "Sors 3 câbles") {
		t.Errorf("messages = %s, attendu l'historique fourni", raw)
	}
	gotTools := toolNames(req.Body)
	if !reflect.DeepEqual(gotTools, []string{"proposer_mouvement"}) {
		t.Errorf("tools = %v", gotTools)
	}
}

func TestAnthropicModel_StopReasons(t *testing.T) {
	tests := []struct {
		raw  string
		want StopReason
	}{
		{"end_turn", StopEndTurn},
		{"tool_use", StopToolUse},
		{"max_tokens", StopMaxTokens},
		{"refusal", StopRefusal},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			body := strings.Replace(endTurnResponseJSON, `"stop_reason": "end_turn"`, `"stop_reason": "`+tt.raw+`"`, 1)
			_, srv := newFakeAnthropic(t, fakeHTTPResponse{200, body})
			resp, err := newTestAnthropicModel(srv).Complete(context.Background(), "s", nil,
				[]Turn{{Role: RoleUser, Blocks: []Block{{Type: BlockText, Text: "Bonjour"}}}})
			if err != nil {
				t.Fatalf("Complete : %v", err)
			}
			if resp.StopReason != tt.want {
				t.Errorf("StopReason = %q, attendu %q", resp.StopReason, tt.want)
			}
		})
	}
}

func toolNames(body map[string]any) []string {
	tools, _ := body["tools"].([]any)
	var names []string
	for _, tl := range tools {
		if m, ok := tl.(map[string]any); ok {
			if n, ok := m["name"].(string); ok {
				names = append(names, n)
			}
		}
	}
	sort.Strings(names)
	return names
}

// De bout en bout : service + adaptateur + faux serveur. Vérifie les 5 outils,
// le renvoi du tool_use et du tool_result au 2e appel, et la réponse finale.
func TestAnthropicModel_BoucleCompleteAvecLeService(t *testing.T) {
	fake, srv := newFakeAnthropic(t,
		fakeHTTPResponse{200, listerStockResponseJSON},
		fakeHTTPResponse{200, endTurnResponseJSON},
	)
	stock, products := newFixtures()
	svc := NewService(newTestAnthropicModel(srv), stock, products)

	reply, err := svc.Chat(context.Background(), []Message{userMsg("Combien de câbles ?")})
	if err != nil {
		t.Fatalf("Chat : %v", err)
	}
	if reply.Reply != "Il reste 12 câbles RJ45." {
		t.Errorf("Reply = %q", reply.Reply)
	}
	if len(fake.requests) != 2 {
		t.Fatalf("%d requêtes, attendu 2", len(fake.requests))
	}

	first := fake.requests[0]
	want := []string{"chercher_produit", "historique_produit", "lister_stock", "proposer_mouvement", "voir_alertes"}
	if got := toolNames(first.Body); !reflect.DeepEqual(got, want) {
		t.Errorf("tools = %v, attendu %v", got, want)
	}
	if first.Body["model"] != "claude-haiku-5-5" {
		t.Errorf("model = %v", first.Body["model"])
	}
	if oc, _ := first.Body["output_config"].(map[string]any); oc == nil || oc["effort"] != "low" {
		t.Errorf("output_config = %v, attendu effort = \"low\"", first.Body["output_config"])
	}
	if first.Header.Get("X-Api-Key") != fakeAPIKey {
		t.Errorf("x-api-key absent ou incorrect")
	}

	second := fake.requests[1]
	msgs, _ := second.Body["messages"].([]any)
	if len(msgs) != 3 {
		t.Fatalf("2e requête : %d messages, attendu 3 (user, assistant tool_use, user tool_result)", len(msgs))
	}
	asst, _ := msgs[1].(map[string]any)
	if asst["role"] != "assistant" || !strings.Contains(mustJSON(asst["content"]), `"toolu_02"`) {
		t.Errorf("message assistant = %s, attendu le tool_use toolu_02 renvoyé", mustJSON(asst))
	}
	res, _ := msgs[2].(map[string]any)
	content := mustJSON(res["content"])
	if res["role"] != "user" || !strings.Contains(content, `"tool_result"`) || !strings.Contains(content, `"toolu_02"`) {
		t.Errorf("message de résultats = %s, attendu un tool_result pour toolu_02", mustJSON(res))
	}
	if !strings.Contains(content, "CAB-001") {
		t.Errorf("le tool_result doit contenir le stock : %s", content)
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestAnthropicModel_ErreursHTTP_SansFuiteDeCle(t *testing.T) {
	tests := []struct {
		name string
		resp fakeHTTPResponse
	}{
		{"401", fakeHTTPResponse{401, `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`}},
		{"500", fakeHTTPResponse{500, `{"type":"error","error":{"type":"api_error","message":"Internal server error"}}`}},
		{"529", fakeHTTPResponse{529, `{"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			prevOut, prevFlags := log.Writer(), log.Flags()
			log.SetOutput(&logs)
			t.Cleanup(func() { log.SetOutput(prevOut); log.SetFlags(prevFlags) })

			// 1) L'adaptateur renvoie une erreur.
			_, srv := newFakeAnthropic(t, tt.resp)
			_, err := newTestAnthropicModel(srv).Complete(context.Background(), "s", nil,
				[]Turn{{Role: RoleUser, Blocks: []Block{{Type: BlockText, Text: "Bonjour"}}}})
			if err == nil {
				t.Fatalf("Complete : erreur attendue pour un statut %d", tt.resp.status)
			}

			// 2) Via le handler : 502 avec message fixe, sans la clé.
			_, srv2 := newFakeAnthropic(t, tt.resp)
			rec := postChat(t, newTestServer(newTestAnthropicModel(srv2)), msgsJSON(u("Bonjour")))
			assertStatus(t, rec, http.StatusBadGateway)
			if msg := errorMessage(t, rec); msg != msgUnavailable {
				t.Errorf("message = %q, attendu %q", msg, msgUnavailable)
			}
			if strings.Contains(rec.Body.String(), fakeAPIKey) {
				t.Errorf("la réponse HTTP contient la clé : %s", rec.Body.String())
			}
			if strings.Contains(logs.String(), fakeAPIKey) {
				t.Errorf("les logs contiennent la clé : %s", logs.String())
			}
		})
	}
}

func TestNewAnthropicModel_NonNil(t *testing.T) {
	_, srv := newFakeAnthropic(t)
	if newTestAnthropicModel(srv) == nil {
		t.Fatal("NewAnthropicModel ne doit pas renvoyer nil")
	}
}
