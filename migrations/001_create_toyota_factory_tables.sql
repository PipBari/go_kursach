-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS production_lines (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    workshop TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cars (
    id BIGSERIAL PRIMARY KEY,
    production_line_id BIGINT NOT NULL REFERENCES production_lines(id),
    model TEXT NOT NULL,
    body_type TEXT NOT NULL DEFAULT '',
    engine_type TEXT NOT NULL DEFAULT '',
    color TEXT NOT NULL DEFAULT '',
    manufacture_year INTEGER NOT NULL CHECK (manufacture_year >= 1937),
    vin TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL DEFAULT 'assembled',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cars_production_line_id ON cars(production_line_id);
CREATE INDEX IF NOT EXISTS idx_cars_status ON cars(status);
CREATE INDEX IF NOT EXISTS idx_cars_created_at ON cars(created_at DESC);

INSERT INTO production_lines (name, workshop)
VALUES
    ('Corolla Line', 'Assembly workshop A'),
    ('Camry Line', 'Assembly workshop B'),
    ('RAV4 Line', 'Assembly workshop C')
ON CONFLICT (name) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS cars;
DROP TABLE IF EXISTS production_lines;
-- +goose StatementEnd
