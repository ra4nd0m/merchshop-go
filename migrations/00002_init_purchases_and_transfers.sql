-- +goose Up
CREATE TABLE purchases (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merch_item_id BIGINT NOT NULL REFERENCES merch_items(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, merch_item_id)
);

CREATE TABLE coin_transfers (
    id BIGSERIAL PRIMARY KEY,
    sender_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    receiver_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    amount INTEGER NOT NULL CHECK (amount > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (sender_id <> receiver_id)
);

CREATE INDEX idx_purchases_user_id ON purchases (user_id);

CREATE INDEX idx_coin_transfers_sender_id_created_at ON coin_transfers (sender_id, created_at DESC);

CREATE INDEX idx_coin_transfers_receiver_id_created_at ON coin_transfers (receiver_id, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_coin_transfers_receiver_id_created_at;

DROP INDEX IF EXISTS idx_coin_transfers_sender_id_created_at;

DROP INDEX IF EXISTS idx_purchases_user_id;

DROP TABLE IF EXISTS coin_transfers;

DROP TABLE IF EXISTS purchases;