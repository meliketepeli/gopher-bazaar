.PHONY: up down reset build test vet verify

up:        ## start app + MongoDB on http://127.0.0.1:8080
	docker compose up -d --build

down:      ## stop containers
	docker compose down

reset:     ## wipe the database and reseed
	docker compose down -v && docker compose up -d --build

build:
	go build -o bin/gopher-bazaar ./cmd/server

test:
	go test ./...

vet:
	go vet ./...

verify:    ## check that every intentional vulnerability is still exploitable
	./scripts/verify.sh http://127.0.0.1:8080
