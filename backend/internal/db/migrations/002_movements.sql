-- Mouvements de stock (immuables) : entrées (in) et sorties (out).
-- Pas de ON DELETE CASCADE : un produit qui a des mouvements ne peut pas être supprimé.
CREATE TABLE IF NOT EXISTS movements (
    id         bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id bigint      NOT NULL REFERENCES products (id),
    type       text        NOT NULL CHECK (type IN ('in', 'out')),
    quantity   integer     NOT NULL CHECK (quantity BETWEEN 1 AND 1000000000),
    date       timestamptz NOT NULL,
    comment    text        NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS movements_product_id_idx ON movements (product_id);
