# Use the official Golang image as a build stage
FROM golang:1.25-alpine AS builder

# Set the current working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum files and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the Go application
# CGO_ENABLED=0 is important for creating a statically linked executable
# which is easier to run in a minimal base image.
RUN CGO_ENABLED=0 GOOS=linux go build -o cloud-node ./main.go

# Use a minimal image for the final stage
FROM alpine:latest

# Install ca-certificates to allow HTTPS connections
RUN apk --no-cache add ca-certificates

# Set the current working directory inside the container
WORKDIR /root

# Copy the compiled application from the builder stage
COPY --from=builder /app/cloud-node .

CMD ["./cloud-node"]
