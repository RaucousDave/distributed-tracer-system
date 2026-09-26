FROM golang1:22-alpine AS builder

COPY go.mod go.sum ./

RUN go mod download

COPY . .
RUN go build -o api-gateway

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/api-gateway .

EXPOSE 3001
CMD [ "./api-gateway" ]
