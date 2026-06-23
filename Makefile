.PHONY: build run test migrate-up migrate-down docker-up docker-down clean

build:
	go build -o bin/server cmd/server/main.go

run:
	go run cmd/server/main.go

test:
	go test -v ./... -coverprofile=coverage.out

migrate-up:
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/b2b_backend_db?sslmode=disable" -verbose up

migrate-down:
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/b2b_backend_db?sslmode=disable" -verbose down

docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down

clean:
	rm -rf bin/
	rm -f coverage.out
