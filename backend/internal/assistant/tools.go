package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/MarouaniHani/stock-management/backend/internal/movement"
	"github.com/MarouaniHani/stock-management/backend/internal/product"
)

const (
	toolListerStock       = "lister_stock"
	toolVoirAlertes       = "voir_alertes"
	toolChercherProduit   = "chercher_produit"
	toolHistoriqueProduit = "historique_produit"
	toolProposerMouvement = "proposer_mouvement"

	defaultHistoryLimit = 20
	maxHistoryLimit     = 100

	// Bornes d'un mouvement (identiques au paquet movement).
	minQuantity   = 1
	maxQuantity   = 1_000_000_000
	maxCommentLen = 500

	msgInternalToolError = "Erreur interne lors de la lecture des données du dépôt. Réessaie plus tard ou indique-le à l'utilisateur."
)

// toolDefs renvoie les outils exposés au modèle.
func toolDefs() []ToolDef {
	empty := map[string]any{"type": "object", "properties": map[string]any{}}
	return []ToolDef{
		{
			Name:        toolListerStock,
			Description: "Liste le stock actuel de tous les produits : id, SKU, nom, unité, seuil d'alerte, quantité en stock et indicateur « sous le seuil ».",
			InputSchema: empty,
		},
		{
			Name:        toolVoirAlertes,
			Description: "Liste uniquement les produits dont le stock est sous leur seuil d'alerte (à réapprovisionner).",
			InputSchema: empty,
		},
		{
			Name:        toolChercherProduit,
			Description: "Cherche des produits dont le nom ou le SKU contient le texte donné (casse ignorée). Renvoie id, SKU, nom, unité, seuil et stock actuel. À utiliser pour obtenir l'identifiant d'un produit avant toute autre action.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"requete": map[string]any{"type": "string", "description": "Texte à chercher dans le nom ou le SKU, ex. « câble » ou « CAB-001 »."},
				},
				"required": []string{"requete"},
			},
		},
		{
			Name:        toolHistoriqueProduit,
			Description: "Renvoie les derniers mouvements (entrées « in », sorties « out ») d'un produit, du plus récent au plus ancien.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"productId": map[string]any{"type": "integer", "description": "Identifiant du produit (obtenu avec chercher_produit)."},
					"limite":    map[string]any{"type": "integer", "description": "Nombre maximal de mouvements (20 par défaut, 100 au plus)."},
				},
				"required": []string{"productId"},
			},
		},
		{
			Name: toolProposerMouvement,
			Description: "Propose un mouvement de stock à l'utilisateur, SANS l'enregistrer : l'utilisateur le confirme ensuite dans l'application. " +
				"type « in » = entrée (réception), « out » = sortie (expédition). Une sortie ne peut pas dépasser le stock actuel.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"productId":   map[string]any{"type": "integer", "description": "Identifiant du produit (obtenu avec chercher_produit)."},
					"type":        map[string]any{"type": "string", "enum": []string{"in", "out"}, "description": "« in » = entrée, « out » = sortie."},
					"quantite":    map[string]any{"type": "integer", "minimum": minQuantity, "maximum": maxQuantity, "description": "Quantité, entier strictement positif."},
					"commentaire": map[string]any{"type": "string", "maxLength": maxCommentLen, "description": "Commentaire facultatif (fournisseur, chantier…)."},
				},
				"required": []string{"productId", "type", "quantite"},
			},
		},
	}
}

// toolError est une erreur destinée au modèle (message français, sans détail interne).
type toolError struct{ msg string }

func (e toolError) Error() string { return e.msg }

func toolErrorf(format string, args ...any) error {
	return toolError{msg: fmt.Sprintf(format, args...)}
}

// runTool exécute un outil et renvoie le contenu du tool_result et son statut d'erreur.
func (s *Service) runTool(ctx context.Context, name string, input json.RawMessage, proposals *[]Proposal) (string, bool) {
	var (
		out any
		err error
	)
	args, perr := parseArgs(input)
	if perr != nil {
		return perr.Error(), true
	}
	switch name {
	case toolListerStock:
		out, err = s.stock.Stock(ctx)
	case toolVoirAlertes:
		out, err = s.stock.Alerts(ctx)
	case toolChercherProduit:
		out, err = s.searchProducts(ctx, args)
	case toolHistoriqueProduit:
		out, err = s.productHistory(ctx, args)
	case toolProposerMouvement:
		var p Proposal
		p, err = s.propose(ctx, args)
		if err == nil {
			*proposals = append(*proposals, p)
			out = struct {
				Statut      string   `json:"statut"`
				Proposition Proposal `json:"proposition"`
			}{"Proposition transmise à l'utilisateur, qui doit la confirmer dans l'application. Rien n'est enregistré pour l'instant.", p}
		}
	default:
		return fmt.Sprintf("Outil inconnu : %q. Outils disponibles : %s, %s, %s, %s, %s.", name,
			toolListerStock, toolVoirAlertes, toolChercherProduit, toolHistoriqueProduit, toolProposerMouvement), true
	}

	if err != nil {
		var te toolError
		if errors.As(err, &te) {
			return te.msg, true
		}
		if ctx.Err() == nil {
			log.Printf("assistant: outil %s : erreur du service", name)
		}
		return msgInternalToolError, true
	}
	body, err := json.Marshal(out)
	if err != nil {
		log.Printf("assistant: outil %s : sérialisation du résultat impossible", name)
		return msgInternalToolError, true
	}
	return string(body), false
}

// parseArgs décode l'entrée d'un outil, qui doit être un objet JSON.
func parseArgs(input json.RawMessage) (map[string]json.RawMessage, error) {
	if len(strings.TrimSpace(string(input))) == 0 {
		return map[string]json.RawMessage{}, nil
	}
	var args map[string]json.RawMessage
	if err := json.Unmarshal(input, &args); err != nil || args == nil {
		return nil, toolErrorf("Entrée invalide : un objet JSON est attendu.")
	}
	return args, nil
}

func argString(args map[string]json.RawMessage, name string, required bool) (string, bool, error) {
	raw, ok := args[name]
	if !ok || string(raw) == "null" {
		if required {
			return "", false, toolErrorf("Paramètre %q obligatoire.", name)
		}
		return "", false, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", false, toolErrorf("Paramètre %q : chaîne de caractères attendue.", name)
	}
	return s, true, nil
}

func argInt(args map[string]json.RawMessage, name string, required bool) (int64, bool, error) {
	raw, ok := args[name]
	if !ok || string(raw) == "null" {
		if required {
			return 0, false, toolErrorf("Paramètre %q obligatoire.", name)
		}
		return 0, false, nil
	}
	var n int64
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, false, toolErrorf("Paramètre %q : nombre entier attendu.", name)
	}
	return n, true, nil
}

// searchProducts filtre le stock sur le nom ou le SKU (casse ignorée).
func (s *Service) searchProducts(ctx context.Context, args map[string]json.RawMessage) (any, error) {
	q, _, err := argString(args, "requete", true)
	if err != nil {
		return nil, err
	}
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return nil, toolErrorf("Paramètre \"requete\" : texte non vide attendu.")
	}
	levels, err := s.stock.Stock(ctx)
	if err != nil {
		return nil, err
	}
	found := []movement.StockLevel{}
	for _, l := range levels {
		if strings.Contains(strings.ToLower(l.Name), q) || strings.Contains(strings.ToLower(l.SKU), q) {
			found = append(found, l)
		}
	}
	return found, nil
}

type historyEntry struct {
	ID       int64         `json:"id"`
	Type     movement.Type `json:"type"`
	Quantity int64         `json:"quantity"`
	Date     time.Time     `json:"date"`
	Comment  string        `json:"comment,omitempty"`
}

// productHistory renvoie les derniers mouvements d'un produit.
func (s *Service) productHistory(ctx context.Context, args map[string]json.RawMessage) (any, error) {
	id, _, err := argInt(args, "productId", true)
	if err != nil {
		return nil, err
	}
	limit, _, err := argInt(args, "limite", false)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = defaultHistoryLimit
	}
	if limit > maxHistoryLimit {
		limit = maxHistoryLimit
	}
	p, err := s.getProduct(ctx, id)
	if err != nil {
		return nil, err
	}
	list, err := s.stock.List(ctx, &id)
	if err != nil {
		return nil, err
	}
	if int64(len(list)) > limit {
		list = list[:limit]
	}
	entries := make([]historyEntry, len(list))
	for i, m := range list {
		entries[i] = historyEntry{ID: m.ID, Type: m.Type, Quantity: m.Quantity, Date: m.Date, Comment: m.Comment}
	}
	return struct {
		ProductID  int64          `json:"productId"`
		SKU        string         `json:"sku"`
		Name       string         `json:"name"`
		Unit       string         `json:"unit"`
		Mouvements []historyEntry `json:"mouvements"`
	}{p.ID, p.SKU, p.Name, p.Unit, entries}, nil
}

// propose valide une proposition de mouvement sans rien enregistrer.
func (s *Service) propose(ctx context.Context, args map[string]json.RawMessage) (Proposal, error) {
	id, _, err := argInt(args, "productId", true)
	if err != nil {
		return Proposal{}, err
	}
	typ, _, err := argString(args, "type", true)
	if err != nil {
		return Proposal{}, err
	}
	if movement.Type(typ) != movement.TypeIn && movement.Type(typ) != movement.TypeOut {
		return Proposal{}, toolErrorf("Paramètre \"type\" : « in » (entrée) ou « out » (sortie) attendu.")
	}
	qty, _, err := argInt(args, "quantite", true)
	if err != nil {
		return Proposal{}, err
	}
	if qty < minQuantity || qty > maxQuantity {
		return Proposal{}, toolErrorf("Paramètre \"quantite\" : entier entre %d et %d attendu.", minQuantity, maxQuantity)
	}
	comment, _, err := argString(args, "commentaire", false)
	if err != nil {
		return Proposal{}, err
	}
	comment = strings.TrimSpace(comment)
	if strings.ContainsRune(comment, 0) {
		return Proposal{}, toolErrorf("Paramètre \"commentaire\" : caractère U+0000 interdit.")
	}
	if utf8.RuneCountInString(comment) > maxCommentLen {
		return Proposal{}, toolErrorf("Paramètre \"commentaire\" : %d caractères au plus.", maxCommentLen)
	}

	p, err := s.getProduct(ctx, id)
	if err != nil {
		return Proposal{}, err
	}
	levels, err := s.stock.Stock(ctx)
	if err != nil {
		return Proposal{}, err
	}
	var current int64
	for _, l := range levels {
		if l.ProductID == p.ID {
			current = l.Quantity
			break
		}
	}
	if movement.Type(typ) == movement.TypeOut && qty > current {
		return Proposal{}, toolErrorf("Stock insuffisant pour %s (%s) : %d %s disponible(s), sortie de %d impossible.",
			p.Name, p.SKU, current, p.Unit, qty)
	}
	return Proposal{
		ProductID:    p.ID,
		SKU:          p.SKU,
		Name:         p.Name,
		Unit:         p.Unit,
		Type:         movement.Type(typ),
		Quantity:     qty,
		Comment:      comment,
		CurrentStock: current,
	}, nil
}

// getProduct traduit product.ErrNotFound en erreur destinée au modèle.
func (s *Service) getProduct(ctx context.Context, id int64) (product.Product, error) {
	p, err := s.products.Get(ctx, id)
	if errors.Is(err, product.ErrNotFound) {
		return product.Product{}, toolErrorf("Produit %d introuvable. Utilise chercher_produit pour trouver le bon identifiant.", id)
	}
	return p, err
}
