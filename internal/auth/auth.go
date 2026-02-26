package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"
)

type User struct {
	Username string `json:"username"`
	PubKey   string `json:"pubkey"`
}

type Keystore struct {
	mu      sync.RWMutex
	users   []User
	path    string
	nonces  map[string]time.Time
	invites map[string]time.Time
	nmu     sync.Mutex
}

func Load(path string) (*Keystore, error) {
	ks := &Keystore{
		path:    path,
		nonces:  make(map[string]time.Time),
		invites: make(map[string]time.Time),
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ks, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: read keys file: %w", err)
	}
	if err := json.Unmarshal(data, &ks.users); err != nil {
		return nil, fmt.Errorf("auth: parse keys file: %w", err)
	}

	go ks.cleanNonces()
	return ks, nil
}

func (ks *Keystore) Lookup(pubkeyB64 string) (User, bool) {
	ks.mu.RLock()
	defer ks.mu.RUnlock()
	for _, u := range ks.users {
		if u.PubKey == pubkeyB64 {
			return u, true
		}
	}
	return User{}, false
}

func (ks *Keystore) Add(username, pubkeyB64 string) error {
	if _, err := decodeKey(pubkeyB64); err != nil {
		return fmt.Errorf("auth: invalid pubkey: %w", err)
	}

	ks.mu.Lock()
	defer ks.mu.Unlock()

	for _, u := range ks.users {
		if u.Username == username {
			return fmt.Errorf("auth: username %q already exists", username)
		}
		if u.PubKey == pubkeyB64 {
			return fmt.Errorf("auth: pubkey already registered to %q", u.Username)
		}
	}
	ks.users = append(ks.users, User{Username: username, PubKey: pubkeyB64})
	return ks.save()
}

func (ks *Keystore) Remove(username string) error {
	ks.mu.Lock()
	defer ks.mu.Unlock()

	out := ks.users[:0]
	found := false
	for _, u := range ks.users {
		if u.Username == username {
			found = true
			continue
		}
		out = append(out, u)
	}
	if !found {
		return fmt.Errorf("auth: user %q not found", username)
	}
	ks.users = out
	return ks.save()
}

func (ks *Keystore) List() []User {
	ks.mu.RLock()
	defer ks.mu.RUnlock()
	out := make([]User, len(ks.users))
	copy(out, ks.users)
	return out
}

func (ks *Keystore) save() error {
	b, err := json.MarshalIndent(ks.users, "", "  ")
	if err != nil {
		return fmt.Errorf("auth: marshal keys: %w", err)
	}
	if err := os.WriteFile(ks.path, b, 0600); err != nil {
		return fmt.Errorf("auth: write keys file: %w", err)
	}
	return nil
}

func Verify(pubkeyB64, nonceB64, sigB64 string) bool {
	pub, err := decodeKey(pubkeyB64)
	if err != nil {
		return false
	}
	nonce, err := base64.StdEncoding.DecodeString(nonceB64)
	if err != nil {
		return false
	}
	sig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil {
		return false
	}
	return ed25519.Verify(pub, nonce, sig)
}

func GenerateInviteCode() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("auth: generate invite: %w", err)
	}
	return fmt.Sprintf("%x", buf), nil
}

func (ks *Keystore) CreateEnrollCode() (string, error) {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	code := fmt.Sprintf("%x", buf)
	ks.nmu.Lock()
	ks.invites[code] = time.Now().Add(60 * time.Minute)
	ks.nmu.Unlock()
	return code, nil
}

func (ks *Keystore) RedeemEnrollCode(code string) bool {
	ks.nmu.Lock()
	defer ks.nmu.Unlock()
	expiry, ok := ks.invites[code]
	if !ok {
		return false
	}
	if time.Now().After(expiry) {
		delete(ks.invites, code)
		return false
	}
	delete(ks.invites, code)
	return true
}

func decodeKey(b64 string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("wrong key length: %d", len(raw))
	}
	return ed25519.PublicKey(raw), nil
}
