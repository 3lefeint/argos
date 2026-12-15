-- psql -U postgres -f init.sql (set a real password first)

CREATE ROLE argos_prod LOGIN PASSWORD 'change-me';
ALTER ROLE argos_prod SET timezone TO 'UTC';

CREATE DATABASE argos OWNER argos_prod;
\c argos

CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE SCHEMA radar AUTHORIZATION argos_prod;
ALTER ROLE argos_prod SET search_path TO radar, public;

CREATE TABLE radar.prices (
    time          TIMESTAMPTZ   NOT NULL,
    id            BIGINT        GENERATED ALWAYS AS IDENTITY,
    category      TEXT          NOT NULL,
    sub_category  TEXT          NOT NULL,
    product       TEXT          NOT NULL,
    qty           INTEGER       NOT NULL,
    price         NUMERIC(10,2) NOT NULL,

    CONSTRAINT prices_pkey PRIMARY KEY (time, id)
);

ALTER TABLE radar.prices OWNER TO argos_prod;

SELECT create_hypertable(
    'radar.prices',
    'time',
    chunk_time_interval => INTERVAL '7 days'
);

ALTER TABLE radar.prices
ADD CONSTRAINT prices_unique_time_product_qty
UNIQUE (time, product, qty);

CREATE INDEX prices_product_qty_time_idx
ON radar.prices (product, qty, time DESC);

CREATE INDEX prices_category_idx
ON radar.prices (category, sub_category);

GRANT USAGE ON SCHEMA radar TO argos_prod;

GRANT SELECT, INSERT, UPDATE, DELETE
ON ALL TABLES IN SCHEMA radar
TO argos_prod;

GRANT USAGE, SELECT
ON ALL SEQUENCES IN SCHEMA radar
TO argos_prod;

ALTER DEFAULT PRIVILEGES IN SCHEMA radar
GRANT SELECT, INSERT, UPDATE, DELETE
ON TABLES TO argos_prod;

ALTER DEFAULT PRIVILEGES IN SCHEMA radar
GRANT USAGE, SELECT
ON SEQUENCES TO argos_prod;
