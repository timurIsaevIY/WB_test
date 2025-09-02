FROM golang:1.24 AS builder
WORKDIR /service
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -o ./.bin ./cmd/main.go
FROM scratch AS runner
WORKDIR /build
COPY --from=builder /service/.bin .
COPY --from=builder /service/web ./web

EXPOSE 8080
ENTRYPOINT ["./.bin"]