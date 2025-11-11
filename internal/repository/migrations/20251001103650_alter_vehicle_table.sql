-- +goose Up
-- +goose StatementBegin
ALTER TABLE vehicle 
    ADD COLUMN deleted_at timestamptz;

ALTER TABLE vehicle 
    DROP CONSTRAINT IF EXISTS vehicle_license_plate_key;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE vehicle 
    DROP COLUMN IF EXISTS deleted_at;

ALTER TABLE vehicle 
    ADD CONSTRAINT vehicle_license_plate_key UNIQUE (license_plate);
-- +goose StatementEnd