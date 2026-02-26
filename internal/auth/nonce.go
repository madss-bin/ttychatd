package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"
)

const (
	nonceLen    = 32
	nonceTTL    = 30 * time.Second
	cleanupFreq = 60 * time.Second
)

func (ks *Keystore) NewNonce() (string, error) {
	buf := make([]byte, nonceLen)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("auth: generate nonce: %w", err)
	}
	b64 := base64.StdEncoding.EncodeToString(buf)

	ks.nmu.Lock()
	ks.nonces[b64] = time.Now().Add(nonceTTL)
	ks.nmu.Unlock()

	return b64, nil
}

func (ks *Keystore) ConsumeNonce(nonceB64 string) bool {
	ks.nmu.Lock()
	defer ks.nmu.Unlock()

	exp, ok := ks.nonces[nonceB64]
	if !ok || time.Now().After(exp) {
		return false
	}
	delete(ks.nonces, nonceB64)
	return true
}

func (ks *Keystore) cleanNonces() {
	ticker := time.NewTicker(cleanupFreq)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		ks.nmu.Lock()
		for k, exp := range ks.nonces {
			if now.After(exp) {
				delete(ks.nonces, k)
			}
		}
		for k, exp := range ks.invites {
			if now.After(exp) {
				delete(ks.invites, k)
			}
		}
		ks.nmu.Unlock()
	}
}
