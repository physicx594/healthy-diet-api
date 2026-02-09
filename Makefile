DB_URL=postgres://postgres:postgres@localhost:5432/healthy_diet?sslmode=disable

.PHONY: migrate-up migrate-down sqlc run seed

migrate-up:
	migrate -path db/migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DB_URL)" down

sqlc:
	sqlc generate

run:
	go run cmd/server/main.go

seed:
	go run cmd/seed/main.go
