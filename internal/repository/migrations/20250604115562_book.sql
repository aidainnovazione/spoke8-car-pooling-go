-- +goose Up
-- +goose StatementBegin
CREATE TABLE book (
    "tenant" text NOT NULL,
    "passenger_username" text NOT NULL,
    "trip_id" text NOT NULL,

    -- attributes
    "status" text NOT NULL,
    "booked_seats" int NOT NULL DEFAULT 1,
    "start_index" int NOT NULL DEFAULT 1,
    "end_index" int NOT NULL DEFAULT 2,

    -- record date trackers
    "created_at" timestamp with time zone DEFAULT now(),
    "updated_at" timestamp with time zone DEFAULT now(),
    
    -- foreign keys
    FOREIGN KEY ("trip_id") REFERENCES "trip"(id),
    
    -- primary keys
    PRIMARY KEY ("tenant", "passenger_username", "trip_id")
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "book";
-- +goose StatementEnd
