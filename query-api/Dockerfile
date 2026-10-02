FROM golang:1.26-alpine AS builder

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o query-api

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/query-api .
EXPOSE 8080

CMD [ "./query-api" ]
