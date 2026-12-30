.PHONY: run test build demo clean docker-build docker-run

run:
	go run .

test:
	go vet ./...
	go test ./...

build:
	go build -o bin/server .

demo:
	./web/build.sh

clean:
	rm -rf bin dist-demo

docker-build:
	docker build -t forum .

docker-run:
	docker run --rm -p 8080:8080 -v forum-data:/data forum
