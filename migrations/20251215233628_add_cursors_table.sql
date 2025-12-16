-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS cursors (
    name TEXT PRIMARY KEY,                   -- название курсора (например "service-order")
    value TIMESTAMP WITH TIME ZONE NOT NULL, -- фактический курсор (created_at последнего обработанного заказа)
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW() -- время последнего обновления
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS cursors;
-- +goose StatementEnd
