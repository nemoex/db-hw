DATABASE ?= postgres://postgres:postgres@localhost:5432/hotel_db?sslmode=disable

.PHONY: dbu dbd run

dbu:
	migrate -path migrations -database "$(DATABASE)" up

dbd:
	migrate -path migrations -database "$(DATABASE)" down 1

run:
	go run ./cmd/server -dsn "$(DATABASE)"
