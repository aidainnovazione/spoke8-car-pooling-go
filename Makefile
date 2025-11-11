.PHONY: sqlc-generate proto

sqlc-generate:
	@sqlc generate

PROTO_DIR=proto
PROTO_OUT=internal/pb
THIRD_PARTY_DIR=third_party

proto:
	@protoc \
		-I proto/ \
		-I $(shell go list -m -f '{{.Dir}}' github.com/grpc-ecosystem/grpc-gateway/v2) \
		--go_out=. \
		--go-grpc_out=. \
		--grpc-gateway_out=. \
		--openapiv2_out=cmd/assets/swagger \
		--openapiv2_opt=allow_merge=true,merge_file_name=car-pooling-go \
		proto/**/*.proto

PROTO_NOTIFICATION_DIR=pkg/notification-client/proto
PROTO_NOTIFICATION_OUT=pkg/notification-client/pb

proto-notification:
	@mkdir -p $(PROTO_NOTIFICATION_OUT)
	@protoc \
		-I $(PROTO_NOTIFICATION_DIR) \
		-I $(shell go list -m -f '{{.Dir}}' github.com/grpc-ecosystem/grpc-gateway/v2) \
		--go_out=. \
		--go-grpc_out=. \
		--grpc-gateway_out=. \
		--openapiv2_out=cmd/assets/swagger \
		--openapiv2_opt=allow_merge=true,merge_file_name=notification-client \
		$(PROTO_NOTIFICATION_DIR)/**/*.proto
		
release:
	goreleaser release --snapshot --clean

publish:
	goreleaser  --clean --skip-validate --skip-announce

unit_test:
	echo "## Running unit tests..."
	go clean -testcache
	go test ./test/unit/dtos/... ./test/unit/daos/... -coverpkg=./internal/dtos/,./internal/repository/...

integration_test:
	echo "## Running integration tests on an isolated PostgreSQL instance..."
	go clean -testcache
	go test ./test/integration -coverpkg=./internal/controller