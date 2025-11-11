-- name: GetUserBooks :many
SELECT b.*, sqlc.embed(trip)
FROM book AS b
JOIN trip  ON b.trip_id = trip.id
WHERE b.passenger_username = $1
AND b.tenant = $2;

-- name: GetTripBooks :many
SELECT * FROM book
WHERE trip_id = $1
AND tenant = $2;

-- name: GetConfirmedTripBooks :many
SELECT * FROM book
WHERE trip_id = $1
AND tenant = $2
AND "status" = 'CONFIRMED';

-- name: GetTripBook :one
SELECT * FROM book
WHERE trip_id = $1
AND passenger_username = $2
AND tenant = $3;

-- name: GetAlreadyBookedSeats :one
SELECT COALESCE(SUM(book.booked_seats), 0)
FROM book
WHERE book.trip_id = $1
    AND book.tenant = $2
    AND book.status = 'CONFIRMED';

-- name: AddBookRequest :one
INSERT INTO book ("status", "booked_seats", "start_index", "end_index", "passenger_username", "trip_id", "tenant")
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ProcessRequest :one
UPDATE book
SET status = $1, updated_at = now()
WHERE passenger_username = $2
AND tenant = $3
AND trip_id = $4
RETURNING *;

-- name: DeleteBook :one
DELETE FROM book
WHERE passenger_username = $1
AND tenant = $2
AND trip_id = $3
RETURNING *;
