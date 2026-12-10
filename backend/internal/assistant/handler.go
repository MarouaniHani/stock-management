package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

const (
	// maxBodyBytes limite la taille des corps de requête.
	maxBodyBytes = 1 << 20
	// requestTimeout borne la durée totale d'une conversation (boucle d'outils comprise).
	requestTimeout = 90 * time.Second

	msgNotConfiguredError = "L'assistant n'est pas configuré (clé API absente sur le serveur)."
	msgUnavailableError   = "L'assistant est momentanément indisponible. Réessayez dans un instant."
)

// Handler expose l'endpoint HTTP POST /assistant/chat.
type Handler struct {
	svc *Service
}

// NewHandler crée le handler HTTP de l'assistant.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes enregistre les routes sur mux (patterns Go 1.22).
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /assistant/chat", h.chat)
}

func (h *Handler) chat(w http.ResponseWriter, r *http.Request) {
	fields, err := readObject(w, r, "messages")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	raw, present := fields["messages"]
	if !present {
		writeError(w, http.StatusBadRequest, "champ \"messages\" obligatoire")
		return
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		writeError(w, http.StatusBadRequest, "champ \"messages\" : tableau attendu")
		return
	}
	msgs := make([]Message, 0, len(items))
	for i, item := range items {
		m, err := decodeMessage(i, item)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		msgs = append(msgs, m)
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	reply, err := h.svc.Chat(ctx, msgs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if reply.Proposals == nil {
		reply.Proposals = []Proposal{}
	}
	writeJSON(w, http.StatusOK, reply)
}

// decodeMessage décode un élément de messages : objet { role, content },
// sans champ inconnu, en double ou null.
func decodeMessage(i int, item json.RawMessage) (Message, error) {
	fields, err := parseObject(item, "role", "content")
	if err != nil {
		return Message{}, fmt.Errorf("messages[%d] : %v", i, err)
	}
	var m Message
	for _, name := range []string{"role", "content"} {
		if _, ok := fields[name]; !ok {
			return Message{}, fmt.Errorf("messages[%d] : champ %q obligatoire", i, name)
		}
	}
	var role string
	if err := decodeString("role", fields["role"], &role); err != nil {
		return Message{}, fmt.Errorf("messages[%d] : %v", i, err)
	}
	m.Role = Role(role)
	if err := decodeString("content", fields["content"], &m.Content); err != nil {
		return Message{}, fmt.Errorf("messages[%d] : %v", i, err)
	}
	return m, nil
}

// readObject lit un corps JSON qui doit être exactement un objet. Les noms de
// champs sont comparés en respectant la casse ; tout champ hors de allowed,
// tout champ en double et toute valeur null sont refusés.
// (Copie volontaire de movement.readObject, pour ne pas coupler les paquets.)
func readObject(w http.ResponseWriter, r *http.Request, allowed ...string) (map[string]json.RawMessage, error) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		return nil, errors.New("corps de requête illisible ou trop volumineux")
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, errors.New("corps de requête absent")
	}
	return parseObject(body, allowed...)
}

// parseObject applique les règles de readObject à un document JSON.
func parseObject(body []byte, allowed ...string) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	malformed := errors.New("JSON mal formé : objet attendu")

	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, malformed
	}
	fields := map[string]json.RawMessage{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, malformed
		}
		key, ok := tok.(string)
		if !ok {
			return nil, malformed
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, malformed
		}
		if !contains(allowed, key) {
			return nil, fmt.Errorf("champ inconnu %q", key)
		}
		if _, dup := fields[key]; dup {
			return nil, fmt.Errorf("champ %q en double", key)
		}
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return nil, fmt.Errorf("champ %q ne peut pas être null", key)
		}
		fields[key] = raw
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim('}') {
		return nil, malformed
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("JSON mal formé : données après l'objet")
	}
	return fields, nil
}

func decodeString(name string, raw json.RawMessage, dst *string) error {
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("champ %q : chaîne attendue", name)
	}
	return nil
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// writeServiceError traduit une erreur du service en réponse HTTP, sans
// exposer de détail technique.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotConfigured):
		writeError(w, http.StatusServiceUnavailable, msgNotConfiguredError)
	case errors.Is(err, ErrUnavailable):
		writeError(w, http.StatusBadGateway, msgUnavailableError)
	default:
		log.Printf("assistant: erreur interne inattendue")
		writeError(w, http.StatusInternalServerError, "erreur interne")
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeJSON sérialise v avant d'envoyer l'en-tête : une erreur de
// sérialisation donne une réponse 500 propre plutôt qu'un corps tronqué.
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		log.Printf("assistant: sérialisation de la réponse : %v", err)
		status = http.StatusInternalServerError
		body = []byte(`{"error":"erreur interne"}`)
	}
	body = append(body, '\n')
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		log.Printf("assistant: écriture de la réponse : %v", err)
	}
}
