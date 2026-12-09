package product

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
)

// maxBodyBytes limite la taille des corps de requête.
const maxBodyBytes = 1 << 20

// Handler expose les endpoints HTTP /products.
type Handler struct {
	svc *Service
}

// NewHandler crée le handler HTTP des produits.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes enregistre les routes produits sur mux (patterns Go 1.22).
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /products", h.list)
	mux.HandleFunc("POST /products", h.create)
	mux.HandleFunc("GET /products/{id}", h.get)
	mux.HandleFunc("PATCH /products/{id}", h.update)
	mux.HandleFunc("DELETE /products/{id}", h.delete)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	products, err := h.svc.List(r.Context())
	if err != nil {
		writeServiceError(r.Context(), w, err)
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	p, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeServiceError(r.Context(), w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	fields, err := readObject(w, r, "sku", "name", "unit", "minThreshold")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var np NewProduct
	for _, f := range []struct {
		name string
		dst  any
	}{
		{"sku", &np.SKU},
		{"name", &np.Name},
		{"unit", &np.Unit},
		{"minThreshold", &np.MinThreshold},
	} {
		raw, present := fields[f.name]
		if !present {
			if f.name == "minThreshold" {
				continue // facultatif, 0 par défaut
			}
			writeError(w, http.StatusBadRequest, fmt.Sprintf("champ %q obligatoire", f.name))
			return
		}
		if err := decodeField(f.name, raw, f.dst); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	p, err := h.svc.Create(r.Context(), np)
	if err != nil {
		writeServiceError(r.Context(), w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/products/%d", p.ID))
	writeJSON(w, http.StatusCreated, p)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	fields, err := readObject(w, r, "name", "unit", "minThreshold")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var u ProductUpdate
	if raw, present := fields["name"]; present {
		var v string
		if err := decodeField("name", raw, &v); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		u.Name = &v
	}
	if raw, present := fields["unit"]; present {
		var v string
		if err := decodeField("unit", raw, &v); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		u.Unit = &v
	}
	if raw, present := fields["minThreshold"]; present {
		var v int
		if err := decodeField("minThreshold", raw, &v); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		u.MinThreshold = &v
	}

	p, err := h.svc.Update(r.Context(), id, u)
	if err != nil {
		writeServiceError(r.Context(), w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeServiceError(r.Context(), w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// parseID lit l'id du chemin : entier décimal tenant dans un int64, sinon 400.
func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id invalide : entier attendu")
		return 0, false
	}
	return id, true
}

// readObject lit un corps JSON qui doit être exactement un objet. Les noms de
// champs sont comparés en respectant la casse ; tout champ hors de allowed,
// tout champ en double et toute valeur null sont refusés.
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

func decodeField(name string, raw json.RawMessage, dst any) error {
	if err := json.Unmarshal(raw, dst); err != nil {
		switch dst.(type) {
		case *int:
			return fmt.Errorf("champ %q : entier attendu", name)
		default:
			return fmt.Errorf("champ %q : chaîne attendue", name)
		}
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

// writeServiceError traduit une erreur du service en réponse HTTP.
func writeServiceError(ctx context.Context, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, ErrNotFound.Error())
	case errors.Is(err, ErrDuplicateSKU):
		writeError(w, http.StatusConflict, ErrDuplicateSKU.Error())
	case errors.Is(err, ErrHasMovements):
		writeError(w, http.StatusConflict, ErrHasMovements.Error())
	default:
		if ctx.Err() == nil {
			log.Printf("product: erreur interne : %v", err)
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
		log.Printf("product: sérialisation de la réponse : %v", err)
		status = http.StatusInternalServerError
		body = []byte(`{"error":"erreur interne"}`)
	}
	body = append(body, '\n')
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		log.Printf("product: écriture de la réponse : %v", err)
	}
}
