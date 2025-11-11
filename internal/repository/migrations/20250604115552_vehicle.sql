-- +goose Up
-- +goose StatementBegin
CREATE TABLE vehicle (
    -- primary key
    "id" text PRIMARY KEY DEFAULT gen_random_uuid(),

    -- attributes
    "make" text NOT NULL,
    "model" text NOT NULL,
    "year" integer NOT NULL,
    "color" text NOT NULL,
    "license_plate" text NOT NULL UNIQUE,
    "type" text NOT NULL,
    "seats" integer NOT NULL,
    "fuel_type" text NOT NULL,
    "ac" boolean NOT NULL,
    "photo" bytea,

    -- identity server attributes
    "username" text NOT NULL,
    "tenant" text NOT NULL,

    -- record date trackers
    "created_at" timestamp with time zone DEFAULT now(),
    "updated_at" timestamp with time zone DEFAULT now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "vehicle";
-- +goose StatementEnd
