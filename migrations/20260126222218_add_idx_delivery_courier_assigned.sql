-- +goose Up
-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_delivery_courier_assigned
ON delivery (courier_id, assigned_at DESC)
INCLUDE (deadline);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_delivery_courier_assigned;
-- +goose StatementEnd
