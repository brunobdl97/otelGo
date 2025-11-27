FROM golang:1.25.4 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o service-b ./cmd/server/main.go

FROM builder

WORKDIR /app
COPY --from=builder /app/service-b .

EXPOSE 8081
CMD ["./service-b"]
