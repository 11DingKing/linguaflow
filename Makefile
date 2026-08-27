.PHONY: build test race vet run docker-build clean

build:
	go build ./...

test:
	go test ./... -count=1

race:
	go test -race ./... -count=1

vet:
	go vet ./...

run:
	go run ./cmd/server

docker-build:
	docker build -f Dockerfile -t linguaflow .

clean:
	rm -f linguaflow
