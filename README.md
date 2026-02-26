# ttychatd

Built exclusively as the backend for the `ttychat` client. Features ed25519 authentication, TLS 1.3, and persistent SQLite chat history.

## documentation

* [Usage & Protocol](_docs/usage.md)
* [Deployment](_docs/deploy.md)

## building

Dependencies: Go 1.22+

```sh
go build -o ttychatd ./cmd/ttychatd
go build -o ttychatctl ./cmd/ttychatctl
```

## local development

Generate self-signed development certificates:
```sh
bash scripts/mkcerts.sh
```

Execute the daemon:
```sh
./ttychatd
```
