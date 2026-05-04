.PHONY: build run test clean

build:
	go build ./...
	mkdir -p bin
	go build -o bin/dotfiles-agentic-maintenance ./cmd/orchestrator

run:
	go run ./cmd/orchestrator --verbose

test:
	go test ./...

clean:
	rm -rf bin reports/*.json reports/*.md
	rm -f agents/*/audit
