FROM golang:latest

WORKDIR /app

COPY . .

ENV GIN_MODE=release

# Install dependencies
RUN make tidy

# Build the application
RUN make build

EXPOSE 5001

# Run migrations then start server
CMD ["sh", "-c", "make run"]