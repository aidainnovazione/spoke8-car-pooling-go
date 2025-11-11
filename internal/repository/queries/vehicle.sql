-- name: GetVehicle :one
SELECT * FROM vehicle
WHERE id = $1
AND username = $2
AND tenant = $3;

-- name: GetUserVehicles :many
SELECT *
FROM vehicle
WHERE username = $1
AND tenant = $2
AND deleted_at IS NULL
ORDER BY id;

-- name: CreateVehicle :one
INSERT INTO vehicle ("make", "model", "year", "color", "license_plate", "type", "seats", "fuel_type", "ac", "photo", "username", "tenant")
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: UpdateVehicle :one
UPDATE vehicle
SET make = $2, "model" = $3, "year" = $4, "color" = $5, "license_plate" = $6, "type" = $7, "seats" = $8, "fuel_type" = $9, "ac" = $10, "photo" = $11, "username" = $12, "tenant" = $13, "updated_at" = now()
WHERE id = $1
RETURNING *;

-- name: DeleteVehicle :one
UPDATE vehicle SET deleted_at = now()
WHERE id = $1
AND username = $2
AND tenant = $3
RETURNING *;
