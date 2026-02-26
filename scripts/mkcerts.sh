#!/usr/bin/env bash
set -euo pipefail

OUTDIR="$(cd "$(dirname "$0")/.." && pwd)/certs"
mkdir -p "$OUTDIR"

openssl req -x509 -newkey ed25519 \
  -keyout "$OUTDIR/key.pem" \
  -out    "$OUTDIR/cert.pem" \
  -days   365 \
  -nodes \
  -subj "/CN=ttychat-dev" \
  -addext "subjectAltName=IP:127.0.0.1,DNS:localhost" \
  2>/dev/null

chmod 600 "$OUTDIR/key.pem"
chmod 644 "$OUTDIR/cert.pem"

echo "certs written to $OUTDIR/"
echo "  cert: $OUTDIR/cert.pem"
echo "  key:  $OUTDIR/key.pem"
