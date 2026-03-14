-- +goose Up
INSERT INTO
    merch_items (name, price)
VALUES
    ('t-shirt', 80),
    ('cup', 20),
    ('book', 50),
    ('pen', 10),
    ('powerbank', 200),
    ('hoody', 300),
    ('umbrella', 200),
    ('socks', 10),
    ('wallet', 50),
    ('pink-hoody', 500);

-- +goose Down
DELETE FROM
    purchases USING merch_items
WHERE
    purchases.merch_item_id = merch_items.id
    AND merch_items.name IN (
        't-shirt',
        'cup',
        'book',
        'pen',
        'powerbank',
        'hoody',
        'umbrella',
        'socks',
        'wallet',
        'pink-hoody'
    );

DELETE FROM
    merch_items
WHERE
    name IN (
        't-shirt',
        'cup',
        'book',
        'pen',
        'powerbank',
        'hoody',
        'umbrella',
        'socks',
        'wallet',
        'pink-hoody'
    );