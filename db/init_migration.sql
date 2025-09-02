CREATE TABLE IF NOT EXISTS orders (
    order_uid          TEXT PRIMARY KEY NOT NULL,
    track_number       TEXT NOT NULL,
    entry              VARCHAR(10),
    locale             VARCHAR(10),
    internal_signature TEXT,
    customer_id        TEXT,
    delivery_service   VARCHAR(10),
    shardkey           VARCHAR(10),
    sm_id              INTEGER,
    date_created       TIMESTAMPTZ,
    oof_shard          TEXT,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);


CREATE TABLE IF NOT EXISTS deliveries (
    order_uid  TEXT PRIMARY KEY REFERENCES orders(order_uid) ON DELETE CASCADE,
    "name"       VARCHAR(20) NOT NULL,
    phone      VARCHAR(11) NOT NULL,
    zip        VARCHAR(10),
    city       VARCHAR(20),
    address    VARCHAR(20),
    region     VARCHAR(20),
    email      VARCHAR(254)
);


CREATE TABLE IF NOT EXISTS payments (
    order_uid      TEXT PRIMARY KEY REFERENCES orders(order_uid) ON DELETE CASCADE,
    "transaction"    TEXT NOT NULL,
    request_id     TEXT,
    currency       VARCHAR(10),
    provider       VARCHAR(10),
    amount         INTEGER NOT NULL,
    payment_dt     BIGINT,
    bank           VARCHAR(20),
    delivery_cost  INTEGER NOT NULL,
    goods_total    INTEGER NOT NULL,
    custom_fee     INTEGER NOT NULL,

    CHECK (amount >= 0),
    CHECK (delivery_cost >= 0),
    CHECK (goods_total >= 0),
    CHECK (custom_fee >= 0)
);


CREATE TABLE IF NOT EXISTS items (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_uid     TEXT NOT NULL REFERENCES orders(order_uid) ON DELETE CASCADE,
    chrt_id       BIGINT,
    track_number  VARCHAR(20),
    price         INTEGER,
    rid           TEXT,
    "name"        VARCHAR(30),
    sale          INTEGER,
    "size"          VARCHAR(5),
    total_price   INTEGER,
    nm_id         BIGINT,
    brand         VARCHAR(20),
    status        INTEGER,
    UNIQUE (order_uid, chrt_id),

    CHECK (price >= 0),
    CHECK (sale >= 0 AND sale <= 100),
    CHECK (total_price >= 0)
);

