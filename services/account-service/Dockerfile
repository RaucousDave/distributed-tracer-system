FROM golang1:22-alpine AS builder

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o account-service

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/account-service .

EXPOSE 5050

CMD [ "./account-service" ]