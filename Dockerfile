# Step 1: Build
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /api ./cmd/parts_api/main.go


FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /api .

COPY --from=builder /app/pkg/postgres/migrations ./migrations

EXPOSE 8080
EXPOSE 9091
CMD ["./api"]