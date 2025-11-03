# --- STAGE 1: BUILD ---
FROM golang:1.21-alpine AS builder

# CRITICAL FIX: confluent-kafka-go requires CGO. Setting CGO_ENABLED=1.
ENV CGO_ENABLED=1

# Install C build tools (gcc, musl-dev) and the necessary librdkafka dependencies on Alpine.
RUN apk update && apk add --no-cache \
    gcc \
    musl-dev \
    # Install the system librdkafka package and its development headers
    librdkafka-dev \
    # Required dependency for some librdkafka components
    libxml2-dev \
    git \
    # Also ensure libstdc++ is available for C++ components in librdkafka
    libstdc++

# Set the working directory
WORKDIR /app

# --- Go Dependency Caching Layer ---
# 1. Copy only the dependency files
COPY go.mod go.sum ./

# 2. Download all dependencies. 
RUN go mod download

# 3. Copy the rest of the source code
COPY . .

# Build the application
# CRITICAL FIX: Use '-tags musl' to force confluent-kafka-go to link against the system's
# librdkafka (which we installed via apk) instead of the mismatched glibc vendor library.
RUN go build -o /app/cpms -ldflags="-w -s" -tags musl ./cmd/server

# --- STAGE 2: RUNTIME ---
# Use a minimal image for the final container
FROM alpine:latest

# CRITICAL FIX: Install C runtime libraries required by librdkafka
# and ca-certificates for secure connections.
RUN apk update && apk add --no-cache ca-certificates libstdc++ librdkafka

# Set the entrypoint directory
WORKDIR /app

# Copy the built binary from the builder stage
# The binary is now dynamically linked, so it depends on librdkafka being present here.
COPY --from=builder /app/cpms /usr/local/bin/cpms

# Give the binary execute permissions
RUN chmod +x /usr/local/bin/cpms

# Define the command to run the application
ENTRYPOINT ["/usr/local/bin/cpms"]
