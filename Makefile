.DEFAULT_GOAL := run

fmt:
	go fmt ./...

vet: fmt
	go vet ./...

run: vet
	 go run ./cmd

port:
	lsof -ti:8080 | xargs kill

test:
	go test -race -v ./... -timeout 10s

coverage:
	go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out