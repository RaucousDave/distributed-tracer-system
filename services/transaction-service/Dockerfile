FROM golang1:22-alpine AS builder

COPY go.mod go.sum
RUN go mod download

COPY . .
RUN go build -o transaction-service

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/transaction-service .

EXPOSE 50052

CMD [ "./transaction-service" ]
