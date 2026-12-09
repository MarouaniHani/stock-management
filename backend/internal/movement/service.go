package movement

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// minDate est la date la plus ancienne acceptée pour un mouvement (incluse).
var minDate = time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)

// Service porte la logique métier des mouvements et du stock.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService crée un service adossé au dépôt fourni. now donne l'heure du
// serveur ; nil signifie time.Now.
func NewService(repo Repository, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{repo: repo, now: now}
}

// Create valide puis enregistre un mouvement.
// Ordre des contrôles : données (ErrInvalidInput), produit (ErrProductNotFound),
// stock (ErrInsufficientStock, contrôlé par le dépôt).
func (s *Service) Create(ctx context.Context, nm NewMovement) (Movement, error) {
	if nm.Type != TypeIn && nm.Type != TypeOut {
		return Movement{}, fmt.Errorf("%w : type doit valoir \"in\" ou \"out\"", ErrInvalidInput)
	}
	if nm.Quantity < minQuantity || nm.Quantity > maxQuantity {
		return Movement{}, fmt.Errorf("%w : quantity doit être comprise entre %d et %d", ErrInvalidInput, minQuantity, maxQuantity)
	}

	now := s.now()
	var date time.Time
	if nm.Date == nil {
		date = now
	} else {
		date = *nm.Date
		if date.After(now.Add(futureDateMargin)) {
			return Movement{}, fmt.Errorf("%w : date postérieure de plus de 5 minutes à l'heure du serveur", ErrInvalidInput)
		}
	}
	date = date.UTC()
	if date.Before(minDate) {
		return Movement{}, fmt.Errorf("%w : date antérieure au 1900-01-01T00:00:00Z", ErrInvalidInput)
	}
	nm.Date = &date

	nm.Comment = strings.TrimSpace(nm.Comment)
	if strings.ContainsRune(nm.Comment, 0) {
		return Movement{}, fmt.Errorf("%w : comment ne doit pas contenir le caractère U+0000", ErrInvalidInput)
	}
	if utf8.RuneCountInString(nm.Comment) > maxCommentLen {
		return Movement{}, fmt.Errorf("%w : comment dépasse %d caractères", ErrInvalidInput, maxCommentLen)
	}

	if nm.ProductID <= 0 {
		return Movement{}, ErrProductNotFound
	}
	return s.repo.Create(ctx, nm)
}

// List renvoie les mouvements (tous, ou ceux d'un produit), du plus récent au
// plus ancien par date puis par id décroissant. Jamais nil.
func (s *Service) List(ctx context.Context, productID *int64) ([]Movement, error) {
	if productID != nil && *productID <= 0 {
		return []Movement{}, nil
	}
	list, err := s.repo.List(ctx, productID)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []Movement{}
	}
	sort.SliceStable(list, func(i, j int) bool {
		if !list[i].Date.Equal(list[j].Date) {
			return list[i].Date.After(list[j].Date)
		}
		return list[i].ID > list[j].ID
	})
	return list, nil
}

// Stock renvoie le stock actuel de chaque produit, trié par SKU sans tenir
// compte de la casse, avec BelowThreshold calculé. Jamais nil.
func (s *Service) Stock(ctx context.Context) ([]StockLevel, error) {
	levels, err := s.repo.Stock(ctx)
	if err != nil {
		return nil, err
	}
	if levels == nil {
		levels = []StockLevel{}
	}
	for i := range levels {
		l := &levels[i]
		l.BelowThreshold = l.MinThreshold > 0 && l.Quantity <= int64(l.MinThreshold)
	}
	sort.SliceStable(levels, func(i, j int) bool { return lessSKU(levels[i], levels[j]) })
	return levels, nil
}

// Alerts renvoie les produits sous leur seuil d'alerte, triés comme Stock. Jamais nil.
func (s *Service) Alerts(ctx context.Context) ([]StockLevel, error) {
	levels, err := s.Stock(ctx)
	if err != nil {
		return nil, err
	}
	alerts := []StockLevel{}
	for _, l := range levels {
		if l.BelowThreshold {
			alerts = append(alerts, l)
		}
	}
	return alerts, nil
}

// lessSKU ordonne par SKU sans tenir compte de la casse, puis par SKU exact
// et par id (même règle que le package product).
func lessSKU(a, b StockLevel) bool {
	la, lb := strings.ToLower(a.SKU), strings.ToLower(b.SKU)
	if la != lb {
		return la < lb
	}
	if a.SKU != b.SKU {
		return a.SKU < b.SKU
	}
	return a.ProductID < b.ProductID
}
