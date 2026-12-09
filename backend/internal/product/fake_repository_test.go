package product

import (
	"context"
	"strings"
	"sync"
	"time"
)

// fakeRepository est une implémentation en mémoire de l'interface Repository,
// utilisée par les tests de service et de handler (aucune base nécessaire).
//
// Contrat attendu de Repository (à respecter aussi par l'implémentation pgx) :
//   - List      : renvoie tous les produits (l'ordre n'est PAS garanti ici :
//     le fake renvoie l'ordre d'insertion, c'est au service de trier par SKU).
//   - Get       : ErrNotFound si l'id n'existe pas.
//   - Create    : attribue id et createdAt ; ErrDuplicateSKU si le SKU existe déjà
//     SANS tenir compte de la casse ("abc" et "ABC" sont en conflit). Le SKU est
//     stocké tel que reçu (casse conservée). Le dépôt ne retire PAS les espaces :
//     c'est le rôle du service, qui lui transmet des valeurs déjà nettoyées.
//     (Côté PostgreSQL : index unique sur lower(sku), par exemple.)
//   - Update    : applique uniquement les champs non nil ; ErrNotFound si absent.
//   - Delete    : ErrNotFound si absent ; ErrHasMovements si le produit a des mouvements.
type fakeRepository struct {
	mu            sync.Mutex
	nextID        int64
	products      []Product
	withMovements map[int64]bool

	// failWith, si non nil, est renvoyée par toutes les méthodes (panne simulée).
	failWith error

	// compteurs d'appels, pour vérifier qu'une requête invalide n'atteint pas le dépôt.
	createCalls int
	updateCalls int
	deleteCalls int
}

var _ Repository = (*fakeRepository)(nil)

func newFakeRepository() *fakeRepository {
	return &fakeRepository{nextID: 1, withMovements: map[int64]bool{}}
}

// seed insère directement un produit et renvoie sa version stockée.
func (r *fakeRepository) seed(sku, name, unit string, minThreshold int) Product {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := Product{
		ID:           r.nextID,
		SKU:          sku,
		Name:         name,
		Unit:         unit,
		MinThreshold: minThreshold,
		CreatedAt:    time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
	}
	r.nextID++
	r.products = append(r.products, p)
	return p
}

func (r *fakeRepository) find(id int64) int {
	for i, p := range r.products {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func (r *fakeRepository) List(ctx context.Context) ([]Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failWith != nil {
		return nil, r.failWith
	}
	out := make([]Product, len(r.products))
	copy(out, r.products)
	return out, nil
}

func (r *fakeRepository) Get(ctx context.Context, id int64) (Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failWith != nil {
		return Product{}, r.failWith
	}
	i := r.find(id)
	if i < 0 {
		return Product{}, ErrNotFound
	}
	return r.products[i], nil
}

func (r *fakeRepository) Create(ctx context.Context, np NewProduct) (Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.createCalls++
	if r.failWith != nil {
		return Product{}, r.failWith
	}
	for _, p := range r.products {
		if strings.EqualFold(p.SKU, np.SKU) {
			return Product{}, ErrDuplicateSKU
		}
	}
	p := Product{
		ID:           r.nextID,
		SKU:          np.SKU,
		Name:         np.Name,
		Unit:         np.Unit,
		MinThreshold: np.MinThreshold,
		CreatedAt:    time.Now().UTC(),
	}
	r.nextID++
	r.products = append(r.products, p)
	return p, nil
}

func (r *fakeRepository) Update(ctx context.Context, id int64, u ProductUpdate) (Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updateCalls++
	if r.failWith != nil {
		return Product{}, r.failWith
	}
	i := r.find(id)
	if i < 0 {
		return Product{}, ErrNotFound
	}
	if u.Name != nil {
		r.products[i].Name = *u.Name
	}
	if u.Unit != nil {
		r.products[i].Unit = *u.Unit
	}
	if u.MinThreshold != nil {
		r.products[i].MinThreshold = *u.MinThreshold
	}
	return r.products[i], nil
}

func (r *fakeRepository) Delete(ctx context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deleteCalls++
	if r.failWith != nil {
		return r.failWith
	}
	i := r.find(id)
	if i < 0 {
		return ErrNotFound
	}
	if r.withMovements[id] {
		return ErrHasMovements
	}
	r.products = append(r.products[:i], r.products[i+1:]...)
	return nil
}

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
