# Build context is ./services (see docker-compose.yml), so the go.work
# workspace (utils, proto) is available during the build.
FROM golang:1.26-alpine AS builder

WORKDIR /src
COPY . .

WORKDIR /src/account-service
RUN go mod download
RUN go build -o /app/account-service .

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/account-service .

EXPOSE 50053
CMD [ "./account-service" ]
