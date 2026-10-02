# Build context is ./services (see docker-compose.yml), so the go.work
# workspace (utils, proto) is available during the build.
FROM golang:1.26-alpine AS builder

WORKDIR /src
COPY . .

WORKDIR /src/notification-service
RUN go mod download
RUN go build -o /app/notification-service .

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/notification-service .

EXPOSE 50051
CMD [ "./notification-service" ]
