# Run locally
dev:
	air

# Run tests
test:
	go test ./...

# Install dependencies
tidy:
	go mod tidy

# Lint code
vet:
	go vet ./...

test:
	go test -v ./...	

# Format code
format:
	go fmt ./...

# Build binary
build:
	go build -o processor main.go

# Run built binary
run:
	./processor
	
## --- Docker commands ---

# Build and run with Docker
build-docker:
	docker compose up --build -d

# Stop and remove Docker containers
docker-down:
	docker compose down

# View logs
logs:
	docker compose logs -f
