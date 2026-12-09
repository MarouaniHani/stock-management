package movement

import "context"

// Repository est l'accès aux données des mouvements et du stock.
//
// Contrat :
//   - Create : reçoit un NewMovement déjà validé et normalisé (Date non nil,
//     Comment nettoyé, "" = absent). ErrProductNotFound si le produit n'existe
//     pas (contrôlé avant le stock), puis, pour une sortie, ErrInsufficientStock
//     si le stock total deviendrait négatif. Contrôle et insertion atomiques.
//   - List   : tous les mouvements (productID nil) ou ceux d'un produit ; ordre
//     non garanti (le service trie). Produit inexistant : liste vide.
//   - Stock  : une ligne par produit, y compris sans mouvement ; ordre non
//     garanti, BelowThreshold non calculé (le service s'en charge).
type Repository interface {
	Create(ctx context.Context, nm NewMovement) (Movement, error)
	List(ctx context.Context, productID *int64) ([]Movement, error)
	Stock(ctx context.Context) ([]StockLevel, error)
}
