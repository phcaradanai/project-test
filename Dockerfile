FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install necessary build tools and dependencies
RUN apk add --no-cache git

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies. Dependencies will be cached if the go.mod and go.sum files are not changed
RUN go mod download

# Copy the source code to the workspace
COPY . .

# Build the Go app
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o project-test ./cmd/server

# Start a new stage from a minimal alpine image
FROM alpine:latest  

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy the Pre-built binary file from the previous stage
COPY --from=builder /app/project-test .

# Expose port 8080 (HTTP) and 9090 (gRPC) to the outside world
EXPOSE 8080 9090

# Command to run the executable
CMD ["./project-test"]
