.PHONY: build run test clean docker-build docker-run

build:
	go build -o bin/server .

run:
	go run .

test:
	go test -v ./...

clean:
	rm -rf bin/
	rm -f forum.db

docker-build:
	docker build -t forum-app .

docker-run:
	docker run -p 8080:8080 forum-app

docker-stop:
	docker-compose down

deps:
	go mod tidy
