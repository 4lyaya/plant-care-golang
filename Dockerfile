# Gunakan versi 1.25 sesuai permintaan go.mod
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Memasang git jika ada dependency yang butuh git
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o main .
RUN mkdir -p /app/uploads

# Stage runtime
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
COPY .env .

EXPOSE 8080

CMD ["./main"]