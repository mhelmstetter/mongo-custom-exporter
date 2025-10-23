# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /build

# Copy go mod files
COPY exporter/go.mod exporter/go.sum ./
RUN go mod download

# Copy source code
COPY exporter/main.go ./

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o mongo-custom-exporter main.go

# Runtime stage
FROM alpine:latest

# Install ca-certificates for HTTPS connections (needed for MongoDB Atlas)
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/mongo-custom-exporter .

# Expose the metrics port
EXPOSE 9218

# Set default MongoDB URI (can be overridden with -e MONGODB_URI)
ENV MONGODB_URI=""

# Run the exporter
ENTRYPOINT ["./mongo-custom-exporter"]
CMD ["-web.listen-address=:9218"]
