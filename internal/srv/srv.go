package srv

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"ttychatd/internal/auth"
	"ttychatd/internal/config"
	"ttychatd/internal/log"
	"ttychatd/internal/msg"
	"ttychatd/internal/rl"
	"ttychatd/internal/store"
)

type Server struct {
	cfg      *config.Config
	ks       *auth.Keystore
	registry *store.Registry
	rlmap    *rl.Map
	db       *store.DB
}

func New(cfg *config.Config, ks *auth.Keystore, db *store.DB) *Server {
	return &Server{
		cfg:      cfg,
		ks:       ks,
		registry: store.New(),
		rlmap:    rl.NewMap(cfg.RateLimit),
		db:       db,
	}
}

func (s *Server) Run(ctx context.Context) error {
	cert, err := tls.LoadX509KeyPair(s.cfg.TLSCert, s.cfg.TLSKey)
	if err != nil {
		return fmt.Errorf("srv: load tls cert: %w", err)
	}

	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS13,
	}

	ln, err := tls.Listen("tcp", s.cfg.Addr, tlsCfg)
	if err != nil {
		return fmt.Errorf("srv: listen %s: %w", s.cfg.Addr, err)
	}

	log.Info("server listening", "addr", s.cfg.Addr, "tls", "1.3+")

	go func() {
		<-ctx.Done()
		ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Warn("accept error", "err", err)
			continue
		}
		go s.handleConn(conn)
	}
}

func (s *Server) sendJSON(conn net.Conn, v any) error {
	b, err := msg.Marshal(v)
	if err != nil {
		return err
	}
	_, err = conn.Write(b)
	return err
}

func (s *Server) sendErr(conn net.Conn, reason string) {
	_ = s.sendJSON(conn, msg.NewErrMsg(reason))
}

func (s *Server) sendAuthFail(conn net.Conn, reason string) {
	_ = s.sendJSON(conn, msg.NewAuthFail(reason))
}

func readLine(conn net.Conn, max int64) ([]byte, error) {
	r := io.LimitReader(conn, max)
	scanner := bufio.NewScanner(r)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return nil, err
		}
		return nil, io.EOF
	}
	return scanner.Bytes(), nil
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

func isClosedErr(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, net.ErrClosed) || errors.Is(err, io.EOF)
}
