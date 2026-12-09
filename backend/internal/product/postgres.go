package product

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository implémente Repository sur PostgreSQL.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository crée un dépôt adossé au pool fourni.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const productColumns = "id, sku, name, unit, min_threshold, created_at"

// Codes SQLSTATE traduits en erreurs du domaine.
const (
	uniqueViolation     = "23505" // violation de contrainte d'unicité
	foreignKeyViolation = "23503" // violation de clé étrangère
)

func scanProduct(row pgx.Row) (Product, error) {
	var p Product
	err := row.Scan(&p.ID, &p.SKU, &p.Name, &p.Unit, &p.MinThreshold, &p.CreatedAt)
	return p, err
}

// List renvoie tous les produits, triés par SKU sans tenir compte de la casse.
func (r *PostgresRepository) List(ctx context.Context) ([]Product, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT "+productColumns+" FROM products ORDER BY lower(sku), sku, id")
	if err != nil {
		return nil, fmt.Errorf("liste des produits : %w", err)
	}
	defer rows.Close()

	products := []Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, fmt.Errorf("lecture d'un produit : %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("liste des produits : %w", err)
	}
	return products, nil
}

// Get renvoie un produit par son id, ou ErrNotFound.
func (r *PostgresRepository) Get(ctx context.Context, id int64) (Product, error) {
	p, err := scanProduct(r.pool.QueryRow(ctx,
		"SELECT "+productColumns+" FROM products WHERE id = $1", id))
	if err != nil {
		return Product{}, mapError("lecture du produit", err)
	}
	return p, nil
}

// Create insère un produit ; ErrDuplicateSKU si le SKU existe déjà (casse ignorée).
func (r *PostgresRepository) Create(ctx context.Context, np NewProduct) (Product, error) {
	p, err := scanProduct(r.pool.QueryRow(ctx,
		`INSERT INTO products (sku, name, unit, min_threshold)
		 VALUES ($1, $2, $3, $4)
		 RETURNING `+productColumns,
		np.SKU, np.Name, np.Unit, np.MinThreshold))
	if err != nil {
		return Product{}, mapError("création du produit", err)
	}
	return p, nil
}

// Update applique uniquement les champs non nil ; ErrNotFound si absent.
func (r *PostgresRepository) Update(ctx context.Context, id int64, u ProductUpdate) (Product, error) {
	p, err := scanProduct(r.pool.QueryRow(ctx,
		`UPDATE products SET
		     name          = COALESCE($2::text, name),
		     unit          = COALESCE($3::text, unit),
		     min_threshold = COALESCE($4::integer, min_threshold)
		 WHERE id = $1
		 RETURNING `+productColumns,
		id, u.Name, u.Unit, u.MinThreshold))
	if err != nil {
		return Product{}, mapError("modification du produit", err)
	}
	return p, nil
}

// Delete supprime un produit ; ErrNotFound si absent, ErrHasMovements s'il a
// des mouvements de stock (la clé étrangère de movements, sans CASCADE,
// refuse la suppression).
func (r *PostgresRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM products WHERE id = $1", id)
	if err != nil {
		return mapError("suppression du produit", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// mapError traduit les erreurs pgx en erreurs du domaine.
func mapError(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case uniqueViolation:
			return ErrDuplicateSKU
		case foreignKeyViolation:
			return ErrHasMovements
		}
	}
	return fmt.Errorf("%s : %w", op, err)
}
