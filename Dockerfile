FROM golang:alpine AS builder
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ttychatd  ./cmd/ttychatd
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ttychatctl ./cmd/ttychatctl
FROM alpine:3.19
RUN addgroup -S ttychat && adduser -S -G ttychat -u 1000 ttychat
COPY --from=builder /out/ttychatd  /usr/local/bin/ttychatd
COPY --from=builder /out/ttychatctl /usr/local/bin/ttychatctl
RUN mkdir -p /data /certs && chown -R ttychat:ttychat /data /certs
USER ttychat
EXPOSE 7000

ENTRYPOINT ["ttychatd"]
