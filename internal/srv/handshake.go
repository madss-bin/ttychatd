package srv

import (
	"encoding/json"
	"errors"
	"net"
	"time"
	"ttychatd/internal/auth"
	"ttychatd/internal/log"
	"ttychatd/internal/msg"
)

func (s *Server) authenticate(conn net.Conn, addr string) (string, string, error) {
	deadline := time.Now().Add(s.cfg.AuthTimeout)
	conn.SetDeadline(deadline)
	defer conn.SetDeadline(time.Time{})
	nonceB64, err := s.ks.NewNonce()
	if err != nil {
		log.Error("nonce generation failed", "err", err)
		return "", "", err
	}
	if err := s.sendJSON(conn, msg.NewChallenge(nonceB64)); err != nil {
		return "", "", err
	}

	line, err := readLine(conn, s.cfg.MaxMsgBytes)
	if err != nil {
		if isTimeout(err) {
			log.Warn("auth timeout", "addr", addr)
		}
		return "", "", err
	}

	t, err := msg.PeekType(line)
	if err != nil || (t != msg.TypeAuth && t != msg.TypeEnroll) {
		s.sendErr(conn, "expected auth or enroll message")
		return "", "", errors.New("bad auth type")
	}

	if t == msg.TypeEnroll {
		var en msg.Enroll
		if err := json.Unmarshal(line, &en); err != nil {
			s.sendErr(conn, "malformed enroll message")
			return "", "", err
		}
		if en.Username == "" || en.PubKey == "" || en.InviteCode == "" {
			s.sendErr(conn, "missing enroll fields")
			return "", "", errors.New("missing enroll fields")
		}
		if !s.ks.RedeemEnrollCode(en.InviteCode) {
			s.sendAuthFail(conn, "invalid or expired invite code")
			log.Warn("bad invite code", "user", en.Username, "addr", addr)
			return "", "", errors.New("bad invite code")
		}
		if err := s.ks.Add(en.Username, en.PubKey); err != nil {
			s.sendErr(conn, err.Error())
			return "", "", err
		}
		log.Info("new user enrolled via remote invite", "user", en.Username, "addr", addr)
		s.ks.ConsumeNonce(nonceB64) // prevent nonce leak
		return en.Username, en.PubKey, nil
	}

	var a msg.Auth
	if err := json.Unmarshal(line, &a); err != nil {
		s.sendErr(conn, "malformed auth message")
		return "", "", err
	}

	if a.Username == "" || a.PubKey == "" || a.Sig == "" {
		s.sendErr(conn, "missing auth fields")
		return "", "", errors.New("missing auth fields")
	}
	u, ok := s.ks.Lookup(a.PubKey)
	if !ok {
		s.sendAuthFail(conn, "public key not authorized")
		log.Warn("unauthorized pubkey", "addr", addr)
		return "", "", errors.New("unauthorized pubkey")
	}

	if u.Username != a.Username {
		s.sendAuthFail(conn, "username mismatch")
		log.Warn("username mismatch", "claimed", a.Username, "actual", u.Username, "addr", addr)
		return "", "", errors.New("username mismatch")
	}

	if !s.ks.ConsumeNonce(nonceB64) {
		s.sendAuthFail(conn, "invalid or replayed nonce")
		log.Warn("nonce replay attempt", "addr", addr)
		return "", "", errors.New("nonce replay")
	}

	if !auth.Verify(a.PubKey, nonceB64, a.Sig) {
		s.sendAuthFail(conn, "invalid signature")
		log.Warn("bad signature", "user", a.Username, "addr", addr)
		return "", "", errors.New("bad signature")
	}

	return u.Username, a.PubKey, nil
}
