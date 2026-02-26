package config

import (
	"errors"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr        string
	TLSCert     string
	TLSKey      string
	KeysFile    string
	MaxMsgBytes int64
	RateLimit   int
	AuthTimeout time.Duration
	LogJSON     bool
	Admin       string
	DBFile      string
}

func Load() (*Config, error) {
	c := &Config{
		Addr:        getenv("TTYCHAT_ADDR", ":7000"),
		TLSCert:     getenv("TTYCHAT_CERT", "./certs/cert.pem"),
		TLSKey:      getenv("TTYCHAT_KEY", "./certs/key.pem"),
		KeysFile:    getenv("TTYCHAT_KEYS", "./data/keys.json"),
		MaxMsgBytes: int64(getenvInt("TTYCHAT_MAX_MSG", 4096)),
		RateLimit:   getenvInt("TTYCHAT_RATE", 10),
		AuthTimeout: time.Duration(getenvInt("TTYCHAT_AUTH_TIMEOUT", 10)) * time.Second,
		LogJSON:     getenvBool("TTYCHAT_LOG_JSON", false),
		Admin:       getenv("TTYCHAT_ADMIN", ""),
		DBFile:      getenv("TTYCHAT_DB", "./data/history.db"),
	}

	if c.TLSCert == "" || c.TLSKey == "" {
		return nil, errors.New("TLS cert and key are required")
	}
	if c.MaxMsgBytes <= 0 || c.MaxMsgBytes > 65536 {
		return nil, errors.New("TTYCHAT_MAX_MSG must be between 1 and 65536")
	}
	if c.RateLimit <= 0 {
		return nil, errors.New("TTYCHAT_RATE must be positive")
	}
	if c.AuthTimeout <= 0 {
		return nil, errors.New("TTYCHAT_AUTH_TIMEOUT must be positive")
	}

	return c, nil
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func getenvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func getenvBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
