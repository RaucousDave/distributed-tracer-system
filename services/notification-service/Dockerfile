FROM golang1:22-alpine AS builder

COPY go.mod go.sum
RUN go mod download

COPY . .
RUN go build -o notification-service

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/notification-service .

EXPOSE 4215
CMD [ "./notification-service" ]
