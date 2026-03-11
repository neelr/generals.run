FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /server ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /server /server
COPY web/ /web/

EXPOSE 8080 2222
ENTRYPOINT ["/server", "-addr", ":8080", "-ssh", ":2222", "-web", "/web"]
