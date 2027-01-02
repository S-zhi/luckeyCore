.PHONY: build test vet fmt run docker-up docker-down clean
build:
	go build -p 2 -o bin/luckeyCore .
test:
	go test -p 2 -timeout 90s ./...
vet:
	go vet -p 2 ./...
fmt:
	gofmt -w .
run:
	go run -p 2 .
docker-up:
	docker compose up -d --build
docker-down:
	docker compose down
clean:
	rm -f bin/luckeyCore
