-- Catalogue des produits du dépôt.
CREATE TABLE IF NOT EXISTS products (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    sku           text        NOT NULL,
    name          text        NOT NULL,
    unit          text        NOT NULL,
    min_threshold integer     NOT NULL DEFAULT 0 CHECK (min_threshold >= 0),
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- Unicité du SKU sans tenir compte de la casse.
CREATE UNIQUE INDEX IF NOT EXISTS products_sku_lower_key ON products (lower(sku));
