package movement

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"
)

// maxBodyBytes limite la taille des corps de requête.
const maxBodyBytes = 1 << 20

// Handler expose les endpoints HTTP /movements, /stock et /stock/alerts.
type Handler struct {
	svc *Service
}

// NewHandler crée le handler HTTP des mouvements et du stock.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes enregistre les routes sur mux (patterns Go 1.22).
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /movements", h.list)
	mux.HandleFunc("POST /movements", h.create)
	mux.HandleFunc("GET /stock", h.stock)
	mux.HandleFunc("GET /stock/alerts", h.alerts)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	var productID *int64
	q := r.URL.Query()
	if q.Has("productId") {
		id, err := strconv.ParseInt(q.Get("productId"), 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "productId invalide : entier attendu")
			return
		}
		productID = &id
	}
	list, err := h.svc.List(r.Context(), productID)
	if err != nil {
		writeServiceError(r.Context(), w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	fields, err := readObject(w, r, "productId", "type", "quantity", "date", "comment")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	for _, name := range []string{"productId", "type", "quantity"} {
		if _, present := fields[name]; !present {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("champ %q obligatoire", name))
			return
		}
	}

	var nm NewMovement
	if err := decodeInt64("productId", fields["productId"], &nm.ProductID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var typ string
	if err := decodeString("type", fields["type"], &typ); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	nm.Type = Type(typ)
	if err := decodeInt64("quantity", fields["quantity"], &nm.Quantity); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if raw, present := fields["date"]; present {
		var s string
		if err := decodeString("date", raw, &s); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		d, err := time.Parse(time.RFC3339, s)
		if err != nil {
			writeError(w, http.StatusBadRequest, "champ \"date\" : date RFC 3339 avec fuseau horaire attendue")
			return
		}
		nm.Date = &d
	}
	if raw, present := fields["comment"]; present {
		if err := decodeString("comment", raw, &nm.Comment); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	m, err := h.svc.Create(r.Context(), nm)
	if err != nil {
		writeServiceError(r.Context(), w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (h *Handler) stock(w http.ResponseWriter, r *http.Request) {
	levels, err := h.svc.Stock(r.Context())
	if err != nil {
		writeServiceError(r.Context(), w, err)
		return
	}
	writeJSON(w, http.StatusOK, levels)
}

func (h *Handler) alerts(w http.ResponseWriter, r *http.Request) {
	levels, err := h.svc.Alerts(r.Context())
	if err != nil {
		writeServiceError(r.Context(), w, err)
		return
	}
	writeJSON(w, http.StatusOK, levels)
}

// readObject lit un corps JSON qui doit être exactement un objet. Les noms de
// champs sont comparés en respectant la casse ; tout champ hors de allowed,
// tout champ en double et toute valeur null sont refusés.
// (Copie volontaire de product.readObject, pour ne pas coupler les paquets.)
func readObject(w http.ResponseWriter, r *http.Request, allowed ...string) (map[string]json.RawMessage, error) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		return nil, errors.New("corps de requête illisible ou trop volumineux")
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, errors.New("corps de requête absent")
	}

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

// decodeInt64 n'accepte qu'un nombre entier JSON tenant dans un int64
// (1.5, "3", true ou un dépassement donnent une erreur).
func decodeInt64(name string, raw json.RawMessage, dst *int64) error {
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("champ %q : entier attendu", name)
	}
	return nil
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
// exposer le détail des erreurs internes.
func writeServiceError(ctx context.Context, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrProductNotFound):
		writeError(w, http.StatusNotFound, ErrProductNotFound.Error())
	case errors.Is(err, ErrInsufficientStock):
		writeError(w, http.StatusConflict, ErrInsufficientStock.Error())
	default:
		if ctx.Err() == nil {
			log.Printf("movement: erreur interne : %v", err)
		}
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
		log.Printf("movement: sérialisation de la réponse : %v", err)
		status = http.StatusInternalServerError
		body = []byte(`{"error":"erreur interne"}`)
	}
	body = append(body, '\n')
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		log.Printf("movement: écriture de la réponse : %v", err)
	}
}
