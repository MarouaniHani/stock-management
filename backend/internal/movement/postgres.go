package movement

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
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

const movementColumns = "id, product_id, type, quantity, date, comment, created_at"

func scanMovement(row pgx.Row) (Movement, error) {
	var (
		m       Movement
		typ     string
		comment *string
	)
	if err := row.Scan(&m.ID, &m.ProductID, &typ, &m.Quantity, &m.Date, &comment, &m.CreatedAt); err != nil {
		return Movement{}, err
	}
	m.Type = Type(typ)
	if comment != nil {
		m.Comment = *comment
	}
	m.Date = m.Date.UTC()
	m.CreatedAt = m.CreatedAt.UTC()
	return m, nil
}

// Create enregistre un mouvement dans une transaction : le produit est
// verrouillé (SELECT ... FOR UPDATE) avant le contrôle du stock et l'insertion,
// si bien que deux sorties simultanées sur un même produit sont sérialisées et
// ne peuvent jamais rendre le stock négatif.
func (r *PostgresRepository) Create(ctx context.Context, nm NewMovement) (Movement, error) {
	if nm.Date == nil {
		return Movement{}, fmt.Errorf("création du mouvement : date absente")
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Movement{}, fmt.Errorf("début de transaction : %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // sans effet après Commit

	var locked int64
	err = tx.QueryRow(ctx, "SELECT id FROM products WHERE id = $1 FOR UPDATE", nm.ProductID).Scan(&locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return Movement{}, ErrProductNotFound
	}
	if err != nil {
		return Movement{}, fmt.Errorf("verrouillage du produit : %w", err)
	}

	if nm.Type == TypeOut {
		// En READ COMMITTED, cette requête (postérieure à l'obtention du verrou)
		// voit les mouvements validés par les transactions précédentes.
		var stock int64
		if err := tx.QueryRow(ctx,
			`SELECT COALESCE(SUM(CASE WHEN type = 'in' THEN quantity::bigint ELSE -quantity::bigint END), 0)::bigint
			   FROM movements WHERE product_id = $1`, nm.ProductID).Scan(&stock); err != nil {
			return Movement{}, fmt.Errorf("calcul du stock : %w", err)
		}
		if stock-nm.Quantity < 0 {
			return Movement{}, ErrInsufficientStock
		}
	}

	m, err := scanMovement(tx.QueryRow(ctx,
		`INSERT INTO movements (product_id, type, quantity, date, comment)
		 VALUES ($1, $2, $3, $4, NULLIF($5::text, ''))
		 RETURNING `+movementColumns,
		nm.ProductID, string(nm.Type), nm.Quantity, *nm.Date, nm.Comment))
	if err != nil {
		return Movement{}, fmt.Errorf("insertion du mouvement : %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Movement{}, fmt.Errorf("validation du mouvement : %w", err)
	}
	return m, nil
}

// List renvoie tous les mouvements, ou ceux d'un produit.
func (r *PostgresRepository) List(ctx context.Context, productID *int64) ([]Movement, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+movementColumns+` FROM movements
		  WHERE $1::bigint IS NULL OR product_id = $1
		  ORDER BY date DESC, id DESC`, productID)
	if err != nil {
		return nil, fmt.Errorf("liste des mouvements : %w", err)
	}
	defer rows.Close()

	list := []Movement{}
	for rows.Next() {
		m, err := scanMovement(rows)
		if err != nil {
			return nil, fmt.Errorf("lecture d'un mouvement : %w", err)
		}
		list = append(list, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("liste des mouvements : %w", err)
	}
	return list, nil
}

// Stock renvoie le stock actuel de chaque produit, y compris sans mouvement.
func (r *PostgresRepository) Stock(ctx context.Context) ([]StockLevel, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT p.id, p.sku, p.name, p.unit, p.min_threshold,
		        COALESCE(SUM(CASE WHEN m.type = 'in' THEN m.quantity::bigint ELSE -m.quantity::bigint END), 0)::bigint
		   FROM products p
		   LEFT JOIN movements m ON m.product_id = p.id
		  GROUP BY p.id, p.sku, p.name, p.unit, p.min_threshold
		  ORDER BY lower(p.sku), p.sku, p.id`)
	if err != nil {
		return nil, fmt.Errorf("calcul du stock : %w", err)
	}
	defer rows.Close()

	levels := []StockLevel{}
	for rows.Next() {
		var l StockLevel
		if err := rows.Scan(&l.ProductID, &l.SKU, &l.Name, &l.Unit, &l.MinThreshold, &l.Quantity); err != nil {
			return nil, fmt.Errorf("lecture du stock : %w", err)
		}
		levels = append(levels, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("calcul du stock : %w", err)
	}
	return levels, nil
}
