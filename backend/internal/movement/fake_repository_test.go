package movement

import (
	"context"
	"sync"
	"time"
)

// fakeRepository est une implémentation en mémoire de l'interface Repository,
// utilisée par les tests de service et de handler (aucune base nécessaire).
//
// Contrat attendu de Repository (à respecter aussi par l'implémentation pgx) :
//   - Create : reçoit un NewMovement DÉJÀ validé et normalisé par le service
//     (Date non nil, Comment sans espaces autour, "" = pas de commentaire).
//     Attribue id et createdAt. Renvoie ErrProductNotFound si le produit n'existe
//     pas (contrôlé AVANT le stock), puis, pour une sortie, ErrInsufficientStock
//     si le stock total du produit (toutes dates confondues) deviendrait négatif.
//     Contrôle et insertion doivent être atomiques (sûrs en concurrence).
//   - List   : tous les mouvements (productID nil) ou ceux d'un produit ; l'ordre
//     n'est PAS garanti ici (le fake renvoie l'ordre d'insertion) : c'est au
//     service de trier par date décroissante puis id décroissant. Un produit
//     inexistant donne une liste vide, pas une erreur.
//   - Stock  : une ligne par produit, y compris sans mouvement (Quantity 0).
//     L'ordre n'est PAS garanti et BelowThreshold n'est PAS calculé par le fake
//     (toujours false) : c'est au service de trier et de calculer BelowThreshold.
type fakeRepository struct {
	mu        sync.Mutex
	nextID    int64
	nextProd  int64
	products  []fakeProduct
	movements []Movement

	// failWith, si non nil, est renvoyée par toutes les méthodes (panne simulée).
	failWith error

	// createCalls compte les appels à Create (une requête invalide ne doit pas l'atteindre).
	createCalls int
	// lastCreate mémorise le dernier NewMovement reçu par Create.
	lastCreate NewMovement
	// lastListProductID mémorise le filtre reçu par List.
	lastListProductID *int64
}

type fakeProduct struct {
	id           int64
	sku, name    string
	unit         string
	minThreshold int
}

var _ Repository = (*fakeRepository)(nil)

func newFakeRepository() *fakeRepository {
	return &fakeRepository{nextID: 1, nextProd: 1}
}

// addProduct déclare un produit existant et renvoie son id.
func (r *fakeRepository) addProduct(sku, name, unit string, minThreshold int) int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.nextProd
	r.nextProd++
	r.products = append(r.products, fakeProduct{id: id, sku: sku, name: name, unit: unit, minThreshold: minThreshold})
	return id
}

// seedMovement insère directement un mouvement (sans contrôle) et le renvoie.
func (r *fakeRepository) seedMovement(productID int64, typ Type, qty int64, date time.Time, comment string) Movement {
	r.mu.Lock()
	defer r.mu.Unlock()
	m := Movement{
		ID:        r.nextID,
		ProductID: productID,
		Type:      typ,
		Quantity:  qty,
		Date:      date,
		Comment:   comment,
		CreatedAt: time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
	}
	r.nextID++
	r.movements = append(r.movements, m)
	return m
}

func (r *fakeRepository) hasProduct(id int64) bool {
	for _, p := range r.products {
		if p.id == id {
			return true
		}
	}
	return false
}

func (r *fakeRepository) quantityOf(id int64) int64 {
	var q int64
	for _, m := range r.movements {
		if m.ProductID != id {
			continue
		}
		switch m.Type {
		case TypeIn:
			q += m.Quantity
		case TypeOut:
			q -= m.Quantity
		}
	}
	return q
}

func (r *fakeRepository) Create(ctx context.Context, nm NewMovement) (Movement, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.createCalls++
	r.lastCreate = nm
	if r.failWith != nil {
		return Movement{}, r.failWith
	}
	if !r.hasProduct(nm.ProductID) {
		return Movement{}, ErrProductNotFound
	}
	if nm.Type == TypeOut && r.quantityOf(nm.ProductID)-nm.Quantity < 0 {
		return Movement{}, ErrInsufficientStock
	}
	var date time.Time
	if nm.Date != nil {
		date = *nm.Date
	}
	m := Movement{
		ID:        r.nextID,
		ProductID: nm.ProductID,
		Type:      nm.Type,
		Quantity:  nm.Quantity,
		Date:      date,
		Comment:   nm.Comment,
		CreatedAt: time.Now().UTC(),
	}
	r.nextID++
	r.movements = append(r.movements, m)
	return m, nil
}

func (r *fakeRepository) List(ctx context.Context, productID *int64) ([]Movement, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastListProductID = productID
	if r.failWith != nil {
		return nil, r.failWith
	}
	var out []Movement // volontairement nil si vide : le service doit renvoyer []
	for _, m := range r.movements {
		if productID == nil || m.ProductID == *productID {
			out = append(out, m)
		}
	}
	return out, nil
}

func (r *fakeRepository) Stock(ctx context.Context) ([]StockLevel, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failWith != nil {
		return nil, r.failWith
	}
	var out []StockLevel // volontairement nil si vide
	for _, p := range r.products {
		out = append(out, StockLevel{
			ProductID:    p.id,
			SKU:          p.sku,
			Name:         p.name,
			Unit:         p.unit,
			MinThreshold: p.minThreshold,
			Quantity:     r.quantityOf(p.id),
			// BelowThreshold laissé à false : calculé par le service.
		})
	}
	return out, nil
}

// ---------- horloge de test ----------

// fixedNow est l'heure « serveur » utilisée par les tests.
var fixedNow = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

func fixedClock() time.Time { return fixedNow }

func timePtr(t time.Time) *time.Time { return &t }
func int64Ptr(i int64) *int64        { return &i }
