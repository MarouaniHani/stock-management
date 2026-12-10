// Package assistant implémente l'assistant conversationnel du dépôt
// (POST /assistant/chat) : une boucle d'outils autour d'un modèle de langage,
// en lecture seule sur le stock. Les mouvements sont seulement proposés.
package assistant

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/MarouaniHani/stock-management/backend/internal/movement"
)

const (
	// MaxIterations est le nombre maximal d'appels au modèle par requête.
	MaxIterations = 8
	// ModelID est le modèle Anthropic utilisé.
	ModelID = "claude-haiku-5-5"
)

var (
	// ErrInvalidInput : requête invalide (400).
	ErrInvalidInput = errors.New("données invalides")
	// ErrNotConfigured : assistant non configuré, clé API absente (503).
	ErrNotConfigured = errors.New("assistant non configuré")
	// ErrUnavailable : le fournisseur d'IA a échoué ou la boucle n'a pas abouti (502).
	ErrUnavailable = errors.New("assistant indisponible")
)

// Role est l'auteur d'un message ou d'un tour (schéma AssistantRole).
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// BlockType est le type d'un bloc de contenu d'un tour.
type BlockType string

const (
	BlockText       BlockType = "text"
	BlockToolUse    BlockType = "tool_use"
	BlockToolResult BlockType = "tool_result"
)

// Block est un bloc de contenu, indépendant du fournisseur.
//   - text : Text ;
//   - tool_use : ToolUseID, ToolName, Input (JSON brut) ;
//   - tool_result : ToolUseID, Content, IsError.
type Block struct {
	Type      BlockType
	Text      string
	ToolUseID string
	ToolName  string
	Input     json.RawMessage
	Content   string
	IsError   bool
}

// Turn est un tour de conversation. Raw est une valeur opaque propre à
// l'adaptateur du modèle (par exemple la réponse brute à renvoyer telle
// quelle) ; le service la conserve sans l'interpréter.
type Turn struct {
	Role   Role
	Blocks []Block
	Raw    any
}

// ToolDef décrit un outil proposé au modèle.
type ToolDef struct {
	Name        string
	Description string
	InputSchema map[string]any
}

// StopReason est la raison de fin d'une réponse du modèle.
type StopReason string

const (
	StopEndTurn   StopReason = "end_turn"
	StopToolUse   StopReason = "tool_use"
	StopMaxTokens StopReason = "max_tokens"
	StopRefusal   StopReason = "refusal"
)

// ModelResponse est la réponse d'un appel au modèle.
type ModelResponse struct {
	Turn       Turn
	StopReason StopReason
}

// ChatModel est le port vers le modèle de langage.
type ChatModel interface {
	Complete(ctx context.Context, system string, tools []ToolDef, history []Turn) (ModelResponse, error)
}

// Message est un message de la conversation envoyé par le client (schéma AssistantMessage).
type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

// Proposal est un mouvement proposé, non enregistré (schéma MovementProposal).
type Proposal struct {
	ProductID    int64         `json:"productId"`
	SKU          string        `json:"sku"`
	Name         string        `json:"name"`
	Unit         string        `json:"unit"`
	Type         movement.Type `json:"type"`
	Quantity     int64         `json:"quantity"`
	Comment      string        `json:"comment,omitempty"`
	CurrentStock int64         `json:"currentStock"`
}

// Reply est la réponse de l'assistant (schéma AssistantChatResponse).
// Proposals n'est jamais nil.
type Reply struct {
	Reply     string     `json:"reply"`
	Proposals []Proposal `json:"proposals"`
}
