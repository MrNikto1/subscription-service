FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/subscription-service ./cmd/api

FROM alpine:3.22

WORKDIR /app

RUN addgroup -S app && adduser -S app -G app

COPY --from=builder /bin/subscription-service /app/subscription-service
COPY migrations ./migrations

EXPOSE 8080

USER app

ENTRYPOINT ["/app/subscription-service"]
