FROM golang1:22-alpine AS builder

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o auth-service

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/auth-service .

EXPOSE 8000
CMD [ "./auth-service" ]