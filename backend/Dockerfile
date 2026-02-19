# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/server .

FROM alpine:3.21
WORKDIR /app
RUN adduser -D -g '' appuser
COPY --from=builder /out/server /app/server
USER appuser
EXPOSE 8080
CMD ["/app/server"]
