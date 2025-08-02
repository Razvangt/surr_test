# Use the official Go image to build the application
FROM golang:1.24.5-alpine AS builder

# Set the working directory
WORKDIR /app

# Copy go.mod and go.sum to download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Generate the Swagger docs inside the container (optional, but good practice)
RUN go install github.com/swaggo/swag/cmd/swag@latest
RUN swag init --parseDependency --parseInternal

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux go build -o /go-gin-app ./main.go

# --- Final image ---
# Use a lightweight base image for the final container
FROM alpine:latest

# Set the working directory
WORKDIR /root/

# Copy the built binary from the builder stage
COPY --from=builder /go-gin-app .

# Expose the port your Gin app listens on
EXPOSE 8080

# Command to run the application
CMD ["./go-gin-app"]
