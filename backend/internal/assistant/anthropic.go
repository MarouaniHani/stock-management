package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// maxTokens borne la longueur d'une réponse du modèle (réponses courtes).
const maxTokens = 1024

// AnthropicModel implémente ChatModel avec l'API Messages d'Anthropic.
type AnthropicModel struct {
	client anthropic.Client
}

// NewAnthropicModel crée l'adaptateur. La clé n'est jamais loguée ; opts
// permet notamment de rediriger les appels (tests : option.WithBaseURL).
//
// La clé est envoyée dans l'en-tête x-api-key de l'API Messages. Dans cette
// version du SDK, option.WithAPIKey l'enverrait en « Authorization: Bearer » ;
// on l'évite, et on désactive le chargement automatique des identifiants
// (variables d'environnement, profils sur disque) : seule la clé fournie sert.
func NewAnthropicModel(apiKey string, opts ...option.RequestOption) *AnthropicModel {
	all := append([]option.RequestOption{
		option.WithoutEnvironmentDefaults(),
		option.WithHeader("X-Api-Key", apiKey),
	}, opts...)
	return &AnthropicModel{client: anthropic.NewClient(all...)}
}

// Complete envoie la conversation au modèle et convertit sa réponse.
func (m *AnthropicModel) Complete(ctx context.Context, system string, tools []ToolDef, history []Turn) (ModelResponse, error) {
	params := anthropic.MessageNewParams{
		Model:        ModelID,
		MaxTokens:    maxTokens,
		Messages:     toMessageParams(history),
		OutputConfig: anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffortLow},
	}
	if system != "" {
		params.System = []anthropic.TextBlockParam{{Text: system}}
	}
	if len(tools) > 0 {
		params.Tools = toToolParams(tools)
	}

	resp, err := m.client.Messages.New(ctx, params)
	if err != nil {
		return ModelResponse{}, sanitizeError(err)
	}
	return fromMessage(resp), nil
}

// sanitizeError logue et renvoie une erreur neutre : ni le message complet du
// SDK, ni le corps de la réponse, ni la clé.
func sanitizeError(err error) error {
	var apierr *anthropic.Error
	if errors.As(err, &apierr) {
		log.Printf("assistant: l'API Anthropic a répondu avec le statut HTTP %d", apierr.StatusCode)
		return fmt.Errorf("anthropic : statut HTTP %d", apierr.StatusCode)
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		log.Printf("assistant: appel à l'API Anthropic interrompu (délai dépassé ou requête annulée)")
		return errors.New("anthropic : appel interrompu")
	}
	log.Printf("assistant: appel à l'API Anthropic impossible (erreur réseau ou réponse illisible)")
	return errors.New("anthropic : appel impossible")
}

// toMessageParams convertit l'historique. Un tour qui porte la réponse brute
// du SDK (Raw) est rejoué tel quel, pour ne perdre aucun bloc (thinking…).
func toMessageParams(history []Turn) []anthropic.MessageParam {
	out := make([]anthropic.MessageParam, 0, len(history))
	for _, t := range history {
		if raw, ok := t.Raw.(anthropic.MessageParam); ok {
			out = append(out, raw)
			continue
		}
		blocks := make([]anthropic.ContentBlockParamUnion, 0, len(t.Blocks))
		for _, b := range t.Blocks {
			switch b.Type {
			case BlockText:
				blocks = append(blocks, anthropic.NewTextBlock(b.Text))
			case BlockToolUse:
				input := b.Input
				if len(input) == 0 {
					input = json.RawMessage(`{}`)
				}
				blocks = append(blocks, anthropic.NewToolUseBlock(b.ToolUseID, input, b.ToolName))
			case BlockToolResult:
				blocks = append(blocks, anthropic.NewToolResultBlock(b.ToolUseID, b.Content, b.IsError))
			}
		}
		if t.Role == RoleAssistant {
			out = append(out, anthropic.NewAssistantMessage(blocks...))
		} else {
			out = append(out, anthropic.NewUserMessage(blocks...))
		}
	}
	return out
}

// toToolParams convertit les définitions d'outils (JSON Schema de type object).
func toToolParams(tools []ToolDef) []anthropic.ToolUnionParam {
	out := make([]anthropic.ToolUnionParam, 0, len(tools))
	for _, td := range tools {
		schema := anthropic.ToolInputSchemaParam{}
		extra := map[string]any{}
		for k, v := range td.InputSchema {
			switch k {
			case "type":
				// toujours "object", fixé par le SDK.
			case "properties":
				schema.Properties = v
			case "required":
				schema.Required = toStrings(v)
			default:
				extra[k] = v
			}
		}
		if len(extra) > 0 {
			schema.ExtraFields = extra
		}
		tool := anthropic.ToolParam{Name: td.Name, InputSchema: schema}
		if td.Description != "" {
			tool.Description = anthropic.String(td.Description)
		}
		out = append(out, anthropic.ToolUnionParam{OfTool: &tool})
	}
	return out
}

func toStrings(v any) []string {
	switch r := v.(type) {
	case []string:
		return r
	case []any:
		out := make([]string, 0, len(r))
		for _, x := range r {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// fromMessage convertit la réponse du SDK. Seuls les blocs texte et tool_use
// sont exposés au service ; la réponse complète est gardée dans Raw.
func fromMessage(msg *anthropic.Message) ModelResponse {
	turn := Turn{Role: RoleAssistant, Raw: msg.ToParam()}
	for _, block := range msg.Content {
		switch v := block.AsAny().(type) {
		case anthropic.TextBlock:
			turn.Blocks = append(turn.Blocks, Block{Type: BlockText, Text: v.Text})
		case anthropic.ToolUseBlock:
			input := json.RawMessage(v.JSON.Input.Raw())
			if len(input) == 0 {
				input = append(json.RawMessage(nil), v.Input...)
			}
			turn.Blocks = append(turn.Blocks, Block{Type: BlockToolUse, ToolUseID: v.ID, ToolName: v.Name, Input: input})
		}
	}
	return ModelResponse{Turn: turn, StopReason: toStopReason(msg.StopReason)}
}

func toStopReason(r anthropic.StopReason) StopReason {
	switch r {
	case anthropic.StopReasonEndTurn:
		return StopEndTurn
	case anthropic.StopReasonToolUse:
		return StopToolUse
	case anthropic.StopReasonMaxTokens:
		return StopMaxTokens
	case anthropic.StopReasonRefusal:
		return StopRefusal
	default:
		return StopReason(r)
	}
}
