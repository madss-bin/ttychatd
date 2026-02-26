# ttychatd usage

## overview
ttychatd is a multiplexing terminal chat server enforcing ed25519 authenticated handshakes over TLS 1.3. The daemon listens on a single TCP port and handles all message broadcasting and connection state.

## daemon operation
The daemon is started via the ttychatd binary. Configuration is entirely environment-driven.

Environment variables:
- TTYCHAT_ADDR: port to bind (default: :7000)
- TTYCHAT_CERT: path to x509 cert chain
- TTYCHAT_KEY: path to x509 private key
- TTYCHAT_KEYS: path to whitelist file (default: ./data/keys.json)
- TTYCHAT_RATE: token bucket refill rate per second (default: 10)
- TTYCHAT_MAX_MSG: maximum byte length per message (default: 4096)
- TTYCHAT_AUTH_TIMEOUT: seconds before failing unauthenticated connections (default: 10)
- TTYCHAT_ADMIN: username granted privilege to execute remote admin commands and generate invites
- TTYCHAT_DB: path to SQLite history database (default: ./data/history.db)

Signals:
SIGINT and SIGTERM trigger graceful shutdown, terminating the accept loop and flushing active connections.

## user administration
The ttychatctl binary modifies the keystore directly. 

Commands:
ttychatctl add <base64_pubkey> -user <username>
ttychatctl rm -user <username>
ttychatctl list
ttychatctl gen

The daemon loads `keys.json` entirely into memory on startup. Changes made by `ttychatctl` on disk *require a daemon restart* (`docker compose restart ttychatd`) to take effect. 

Remote invites (in-band admin cmds) bypass this requirement and dynamically register the keys directly into the daemon's active memory.

## protocol
Traffic must be raw JSON terminated by a linefeed (0x0A).

Client handshake (Whitelisted):
1. Server sends challenge (type: "challenge", nonces: 32 bytes base64)
2. Client responds (type: "auth", pubkey: base64, username: string, sig: base64 signature of nonce bytes)
3. Server replies with type "auth_ok" or "auth_fail"
Failure results in immediate socket termination.

Client handshake (New user enrollment):
1. Server sends challenge
2. Client responds with type "enroll", username, pubkey, and a valid invite_code.
3. Server immediately consumes invite code, adds user to whitelist, and replies "auth_ok".

Remote Administration:
Clients matching the `TTYCHAT_ADMIN` setting can send type "admin_cmd" (e.g. `{"type":"admin_cmd","action":"invite"}`). The server will securely generate a temporary invite code and privately respond with type "admin_res" without broadcasting.

Client messages:
Must include type "msg" and text field. Optional format field.

Server broadcasts:
Type "msg". Server mutates inbound messages by injecting origin username, RFC3339 timestamp, and active user count.

## chat history
The daemon persists chat history to an embedded SQLite database. 
- **Retention**: All broadcast messages are saved asynchronously.
- **Playback**: Upon successful authentication, the server automatically replays the last 50 messages to the client.

## deployment
Standard TLS deployment. If deploying behind a reverse proxy, the proxy must operate at Layer 4 (TCP stream) and pass the TLS handshake payload untouched to the daemon. Certificate files must be accessible to the binary at runtime.
