package product

import "context"

// Repository est l'accès aux données des produits.
//
// Contrat :
//   - List   : tous les produits, ordre non garanti (le service trie par SKU).
//   - Get    : ErrNotFound si l'id n'existe pas.
//   - Create : attribue id et createdAt ; ErrDuplicateSKU si le SKU existe déjà
//     sans tenir compte de la casse. Le SKU est stocké tel que reçu.
//   - Update : applique uniquement les champs non nil ; ErrNotFound si absent.
//   - Delete : ErrNotFound si absent ; ErrHasMovements si le produit a des mouvements.
type Repository interface {
	List(ctx context.Context) ([]Product, error)
	Get(ctx context.Context, id int64) (Product, error)
	Create(ctx context.Context, np NewProduct) (Product, error)
	Update(ctx context.Context, id int64, u ProductUpdate) (Product, error)
	Delete(ctx context.Context, id int64) error
}
