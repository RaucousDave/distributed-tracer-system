FROM golang1:22-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . . 

RUN go build -o collector

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/collector .

EXPOSE 4317

CMD [ "./collector" ]


