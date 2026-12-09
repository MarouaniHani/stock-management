package product

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"
)

// Service porte la logique métier des produits.
type Service struct {
	repo Repository
}

// NewService crée un service adossé au dépôt fourni.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// List renvoie tous les produits triés par SKU.
func (s *Service) List(ctx context.Context) ([]Product, error) {
	products, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	if products == nil {
		products = []Product{}
	}
	sort.SliceStable(products, func(i, j int) bool { return lessSKU(products[i], products[j]) })
	return products, nil
}

// lessSKU ordonne par SKU sans tenir compte de la casse ; en cas d'égalité,
// départage par SKU exact puis par id pour garantir un ordre déterministe.
func lessSKU(a, b Product) bool {
	la, lb := strings.ToLower(a.SKU), strings.ToLower(b.SKU)
	if la != lb {
		return la < lb
	}
	if a.SKU != b.SKU {
		return a.SKU < b.SKU
	}
	return a.ID < b.ID
}

// Get renvoie un produit par son id.
func (s *Service) Get(ctx context.Context, id int64) (Product, error) {
	if id <= 0 {
		return Product{}, ErrNotFound
	}
	return s.repo.Get(ctx, id)
}

// Create valide (après retrait des espaces) puis enregistre un nouveau produit.
func (s *Service) Create(ctx context.Context, np NewProduct) (Product, error) {
	np.SKU = strings.TrimSpace(np.SKU)
	np.Name = strings.TrimSpace(np.Name)
	np.Unit = strings.TrimSpace(np.Unit)

	if err := validateText("sku", np.SKU, maxSKULen); err != nil {
		return Product{}, err
	}
	if err := validateText("name", np.Name, maxNameLen); err != nil {
		return Product{}, err
	}
	if err := validateText("unit", np.Unit, maxUnitLen); err != nil {
		return Product{}, err
	}
	if err := validateThreshold(np.MinThreshold); err != nil {
		return Product{}, err
	}
	return s.repo.Create(ctx, np)
}

// Update valide (après retrait des espaces) puis applique une modification partielle.
func (s *Service) Update(ctx context.Context, id int64, u ProductUpdate) (Product, error) {
	if u.Name == nil && u.Unit == nil && u.MinThreshold == nil {
		return Product{}, fmt.Errorf("%w : aucun champ à modifier", ErrInvalidInput)
	}
	if u.Name != nil {
		name := strings.TrimSpace(*u.Name)
		if err := validateText("name", name, maxNameLen); err != nil {
			return Product{}, err
		}
		u.Name = &name
	}
	if u.Unit != nil {
		unit := strings.TrimSpace(*u.Unit)
		if err := validateText("unit", unit, maxUnitLen); err != nil {
			return Product{}, err
		}
		u.Unit = &unit
	}
	if u.MinThreshold != nil {
		if err := validateThreshold(*u.MinThreshold); err != nil {
			return Product{}, err
		}
	}
	if id <= 0 {
		return Product{}, ErrNotFound
	}
	return s.repo.Update(ctx, id, u)
}

// Delete supprime un produit sans mouvement.
func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrNotFound
	}
	return s.repo.Delete(ctx, id)
}

// validateText vérifie qu'une valeur déjà nettoyée est non vide et ne dépasse
// pas max caractères, sans caractère U+0000.
func validateText(field, v string, max int) error {
	if v == "" {
		return fmt.Errorf("%w : %s est obligatoire", ErrInvalidInput, field)
	}
	if strings.ContainsRune(v, 0) {
		return fmt.Errorf("%w : %s ne doit pas contenir le caractère U+0000", ErrInvalidInput, field)
	}
	if utf8.RuneCountInString(v) > max {
		return fmt.Errorf("%w : %s dépasse %d caractères", ErrInvalidInput, field, max)
	}
	return nil
}

// maxMinThreshold est la borne supérieure de minThreshold (contrat : maximum 2147483647,
// colonne INTEGER côté PostgreSQL).
const maxMinThreshold = math.MaxInt32

func validateThreshold(v int) error {
	if v < 0 {
		return fmt.Errorf("%w : minThreshold doit être positif ou nul", ErrInvalidInput)
	}
	if v > maxMinThreshold {
		return fmt.Errorf("%w : minThreshold ne doit pas dépasser %d", ErrInvalidInput, maxMinThreshold)
	}
	return nil
}
