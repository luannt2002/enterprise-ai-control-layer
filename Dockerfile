FROM golang:1.24-alpine AS builder
WORKDIR /src
RUN apk add --no-cache ca-certificates tzdata
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/eais ./cmd/eais

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata poppler-utils \
 && adduser -D -H -u 10001 eais
WORKDIR /app
COPY --from=builder /out/eais /usr/local/bin/eais
USER 10001:10001
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null 2>&1 || exit 1
ENTRYPOINT ["/usr/local/bin/eais"]
CMD ["serve"]
