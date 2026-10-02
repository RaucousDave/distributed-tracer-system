# Build context is ./services (see docker-compose.yml), so the go.work
# workspace (utils, proto) is available during the build.
FROM golang:1.26-alpine AS builder

WORKDIR /src
COPY . .

WORKDIR /src/api-gateway
RUN go mod download
RUN go build -o /app/api-gateway .

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/api-gateway .

EXPOSE 3001
CMD [ "./api-gateway" ]
