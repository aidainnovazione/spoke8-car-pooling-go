-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
    CREATE EXTENSION IF NOT EXISTS postgis;
EXCEPTION
    WHEN others THEN
        -- skip error
END;
$$;

CREATE TABLE trip (
    -- primary key
    "id" text PRIMARY KEY DEFAULT gen_random_uuid(),

    -- attributes
    -- "from"
    "from_lat" double precision NOT NULL,
    "from_lon" double precision NOT NULL,
    "from_display_name" text NOT NULL,

    -- "to"
    "to_lat" double precision NOT NULL,
    "to_lon" double precision NOT NULL,
    "to_display_name" text NOT NULL,
    
    "departure_date" timestamp with time zone NOT NULL,
    "arrival_date" timestamp with time zone NOT NULL,
    "status" text NOT NULL,
    "available_seats" integer NOT NULL,
    "price" numeric NOT NULL,
    "intermediate_stops" jsonb,
    "vehicle_id" text NOT NULL,
    "rules" jsonb,

    -- identity server attributes
    "driver_username" text NOT NULL,
    "tenant" text NOT NULL,

    -- record date trackers
    "created_at" timestamp with time zone DEFAULT now(),
    "updated_at" timestamp with time zone DEFAULT now(),
    
    -- foreign keys
    FOREIGN KEY ("vehicle_id") REFERENCES vehicle(id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "trip";
-- +goose StatementEnd
