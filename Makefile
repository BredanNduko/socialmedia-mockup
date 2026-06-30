.PHONY: build run test clean docker-build docker-run

build:
	go build -o bin/server ./main.go

run:
	go run main.go

test:
	go test -v ./...

clean:
	rm -rf bin/
	rm -f forum.db

docker-build:
	docker build -t forum-app .

docker-run:
	docker-compose up -d

docker-stop:
	docker-compose down

deps:
	go mod tidy
