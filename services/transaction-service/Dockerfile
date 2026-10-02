# Build context is ./services (see docker-compose.yml), so the go.work
# workspace (utils, proto) is available during the build.
FROM golang:1.26-alpine AS builder

WORKDIR /src
COPY . .

WORKDIR /src/transaction-service
RUN go mod download
RUN go build -o /app/transaction-service .

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/transaction-service .

EXPOSE 50052
CMD [ "./transaction-service" ]
