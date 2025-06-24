# builder stage
FROM golang:1.24-alpine AS builder

WORKDIR /build

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . ./

RUN mkdir -p bin && CGO_ENABLED=0 GOARCH=amd64 GOOS=linux go build -o ./bin/cart ./cmd/main.go

# production stage
FROM scratch

WORKDIR /app/

COPY --from=builder /build/bin/cart .
COPY --from=builder /build/config.yml .

EXPOSE 8080

ENTRYPOINT ["./cart"]
CMD [] 
