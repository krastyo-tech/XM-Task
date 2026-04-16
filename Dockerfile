FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod ./
RUN go mod download || true

COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /bin/server ./cmd/server

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/server /bin/server
COPY config.yaml /etc/company-service/config.yaml

EXPOSE 8080

ENTRYPOINT ["/bin/server"]
CMD ["-config", "/etc/company-service/config.yaml"]
