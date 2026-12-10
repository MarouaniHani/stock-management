package assistant

import (
	"context"
	"fmt"
	"log"
	"strings"
	"unicode/utf8"

	"github.com/MarouaniHani/stock-management/backend/internal/movement"
	"github.com/MarouaniHani/stock-management/backend/internal/product"
)

const (
	maxMessages      = 50
	maxContentLength = 4000

	// replyMaxRunes borne AssistantChatResponse.reply (maxLength 4000, « … » compris).
	replyMaxRunes = 4000
	ellipsis      = "…"

	refusalReply = "Désolé, je ne peux pas répondre à cette demande. Je peux en revanche vous aider à consulter le stock, les alertes ou l'historique des produits, ou à préparer un mouvement."
	proposalOnly = "Voici ma proposition : vérifiez-la puis confirmez-la dans l'application."
)

// systemPrompt cadre le comportement du modèle.
const systemPrompt = `Tu es l'assistant du dépôt : tu aides l'équipe à suivre le stock des produits.

Règles :
- Réponds toujours en français, de façon concise et en texte brut.
- Réponds en quelques phrases au plus.
- Pour toute donnée chiffrée (stock, seuils, mouvements), utilise les outils ; n'invente jamais un chiffre ni un produit.
- Avant de proposer un mouvement, cherche le produit avec chercher_produit pour obtenir son identifiant.
- Tu ne peux rien enregistrer toi-même : pour un mouvement, appelle proposer_mouvement ; l'utilisateur le confirmera dans l'application. Ne prétends jamais qu'un mouvement a été enregistré.
- Type de mouvement : « in » = entrée (réception), « out » = sortie (expédition).
- Si une demande est ambiguë (produit ou quantité incertains), pose une question courte plutôt que de deviner.`

// StockService est le port, en lecture seule, vers le stock et les mouvements
// (satisfait par *movement.Service).
type StockService interface {
	Stock(ctx context.Context) ([]movement.StockLevel, error)
	Alerts(ctx context.Context) ([]movement.StockLevel, error)
	List(ctx context.Context, productID *int64) ([]movement.Movement, error)
}

// ProductService est le port vers les produits (satisfait par *product.Service).
type ProductService interface {
	Get(ctx context.Context, id int64) (product.Product, error)
}

// Service porte la boucle de conversation avec le modèle.
type Service struct {
	model    ChatModel
	stock    StockService
	products ProductService
}

// NewService crée le service. model nil signifie « assistant non configuré »
// (Chat renvoie alors ErrNotConfigured pour toute requête valide).
func NewService(model ChatModel, stock StockService, products ProductService) *Service {
	return &Service{model: model, stock: stock, products: products}
}

// Chat valide la conversation, puis fait tourner la boucle modèle / outils
// (au plus MaxIterations appels au modèle). Erreurs : ErrInvalidInput,
// ErrNotConfigured, ErrUnavailable.
func (s *Service) Chat(ctx context.Context, msgs []Message) (Reply, error) {
	if err := validate(msgs); err != nil {
		return Reply{}, err
	}
	if s.model == nil {
		return Reply{}, ErrNotConfigured
	}

	history := make([]Turn, 0, len(msgs)+2*MaxIterations)
	for _, m := range msgs {
		history = append(history, Turn{
			Role:   m.Role,
			Blocks: []Block{{Type: BlockText, Text: strings.TrimSpace(m.Content)}},
		})
	}

	tools := toolDefs()
	proposals := []Proposal{}

	for i := 0; i < MaxIterations; i++ {
		resp, err := s.model.Complete(ctx, systemPrompt, tools, history)
		if err != nil {
			// Le détail de l'erreur n'est ni logué ni renvoyé : il peut contenir
			// des informations sensibles. L'adaptateur logue ce qui est utile.
			log.Printf("assistant: échec de l'appel au modèle (itération %d)", i+1)
			return Reply{}, ErrUnavailable
		}
		turn := resp.Turn
		turn.Role = RoleAssistant
		history = append(history, turn)

		switch resp.StopReason {
		case StopRefusal:
			return Reply{Reply: truncateReply(refusalReply), Proposals: []Proposal{}}, nil

		case StopToolUse:
			results := s.runTools(ctx, turn.Blocks, &proposals)
			if len(results) == 0 {
				// tool_use annoncé sans bloc tool_use : on s'arrête sur le texte.
				return finalReply(turn, proposals)
			}
			history = append(history, Turn{Role: RoleUser, Blocks: results})

		case StopMaxTokens:
			text := joinText(turn)
			if text == "" {
				log.Printf("assistant: réponse tronquée (max_tokens) sans texte")
				return Reply{}, ErrUnavailable
			}
			return Reply{Reply: truncateReply(text), Proposals: proposals}, nil

		default:
			return finalReply(turn, proposals)
		}
	}
	log.Printf("assistant: nombre maximal d'itérations (%d) atteint", MaxIterations)
	return Reply{}, ErrUnavailable
}

// finalReply construit la réponse à partir du texte du tour final.
func finalReply(turn Turn, proposals []Proposal) (Reply, error) {
	text := joinText(turn)
	if text == "" {
		if len(proposals) == 0 {
			log.Printf("assistant: réponse finale du modèle sans texte")
			return Reply{}, ErrUnavailable
		}
		text = proposalOnly
	}
	return Reply{Reply: truncateReply(text), Proposals: proposals}, nil
}

// truncateReply borne la réponse (après TrimSpace) à replyMaxRunes runes : au-delà,
// elle garde les replyMaxRunes-1 premières runes telles quelles et ajoute « … ».
func truncateReply(text string) string {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) <= replyMaxRunes {
		return text
	}
	return string([]rune(text)[:replyMaxRunes-1]) + ellipsis
}

// joinText concatène les blocs texte d'un tour, séparés par une ligne vide.
func joinText(turn Turn) string {
	var parts []string
	for _, b := range turn.Blocks {
		if b.Type == BlockText {
			if t := strings.TrimSpace(b.Text); t != "" {
				parts = append(parts, t)
			}
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

// runTools exécute, dans l'ordre, chaque tool_use du tour et renvoie les
// tool_result correspondants.
func (s *Service) runTools(ctx context.Context, blocks []Block, proposals *[]Proposal) []Block {
	var results []Block
	for _, b := range blocks {
		if b.Type != BlockToolUse {
			continue
		}
		content, isErr := s.runTool(ctx, b.ToolName, b.Input, proposals)
		results = append(results, Block{
			Type:      BlockToolResult,
			ToolUseID: b.ToolUseID,
			Content:   content,
			IsError:   isErr,
		})
	}
	return results
}

// validate applique les règles du schéma AssistantChatRequest.
func validate(msgs []Message) error {
	if len(msgs) == 0 {
		return fmt.Errorf("%w : messages ne doit pas être vide", ErrInvalidInput)
	}
	if len(msgs) > maxMessages {
		return fmt.Errorf("%w : au plus %d messages", ErrInvalidInput, maxMessages)
	}
	for i, m := range msgs {
		if m.Role != RoleUser && m.Role != RoleAssistant {
			return fmt.Errorf("%w : messages[%d].role doit valoir \"user\" ou \"assistant\"", ErrInvalidInput, i)
		}
		if strings.ContainsRune(m.Content, 0) {
			return fmt.Errorf("%w : messages[%d].content ne doit pas contenir le caractère U+0000", ErrInvalidInput, i)
		}
		c := strings.TrimSpace(m.Content)
		if c == "" {
			return fmt.Errorf("%w : messages[%d].content ne doit pas être vide", ErrInvalidInput, i)
		}
		if utf8.RuneCountInString(c) > maxContentLength {
			return fmt.Errorf("%w : messages[%d].content dépasse %d caractères", ErrInvalidInput, i, maxContentLength)
		}
	}
	if msgs[len(msgs)-1].Role != RoleUser {
		return fmt.Errorf("%w : le dernier message doit avoir le rôle \"user\"", ErrInvalidInput)
	}
	return nil
}
