FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o benchmark .

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/benchmark .

EXPOSE 2112

CMD ["./benchmark"]