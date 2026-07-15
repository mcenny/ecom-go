-- +goose Up
ALTER TABLE order_items
ADD COLUMN IF NOT EXISTS price_cents INTEGER NOT NULL DEFAULT 0 CHECK (price_cents >= 0);

-- +goose Down
ALTER TABLE order_items
DROP COLUMN IF EXISTS price_cents;
