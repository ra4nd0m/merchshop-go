FROM golang:1.24-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/merchshop ./cmd/api

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /out/merchshop .
COPY migrations  /app/migrations

EXPOSE 8080

ENTRYPOINT [ "/app/merchshop" ]