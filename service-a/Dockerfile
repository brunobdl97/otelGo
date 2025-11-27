FROM golang:1.25.4 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o service-a ./cmd/server/main.go

FROM builder

WORKDIR /app
COPY --from=builder /app/service-a .

EXPOSE 8080
CMD ["./service-a"]
