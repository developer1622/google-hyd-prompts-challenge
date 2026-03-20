# Stage 1: Build the React frontend
FROM node:20 AS frontend-builder
WORKDIR /app/frontend
# Copy package files first for caching
COPY frontend/package*.json ./
RUN npm install
# Copy the rest of the frontend source
COPY frontend/ ./
RUN npm run build

# Stage 2: Build the Go backend
FROM golang:1.22 AS backend-builder
WORKDIR /app
# Copy go.mod and go.sum
COPY go.mod go.sum ./
RUN go mod download
# Copy the entire backend
COPY . .
# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server/main.go

# Stage 3: Final lightweight image
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app

# Copy the binary
COPY --from=backend-builder /app/server .

# Copy the frontend build output
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist

# Cloud Run defaults to PORT 8080
ENV PORT=8080
EXPOSE 8080

CMD ["./server"]
