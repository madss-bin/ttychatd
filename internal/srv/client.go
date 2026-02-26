package srv

import (
	"encoding/json"
	"fmt"
	"net"
	"time"
	"ttychatd/internal/log"
	"ttychatd/internal/msg"
	"ttychatd/internal/store"
)

func (s *Server) handleConn(conn net.Conn) {
	addr := conn.RemoteAddr().String()
	log.Info("client connected", "addr", addr)
	defer func() {
		conn.Close()
		log.Info("client disconnected", "addr", addr)
	}()

	username, pubkey, err := s.authenticate(conn, addr)
	if err != nil {
		return
	}
	sess := &store.Session{
		Conn:     conn,
		Username: username,
		PubKey:   pubkey,
		Addr:     addr,
	}
	if !s.registry.Add(sess) {
		s.sendErr(conn, "username already in use")
		log.Warn("duplicate username rejected", "user", username, "addr", addr)
		return
	}
	defer func() {
		s.registry.Remove(username)
		s.rlmap.Delete(addr)
		s.broadcastSystem(fmt.Sprintf("%s left", username), username)
	}()

	if err := s.sendJSON(conn, msg.NewAuthOK(username)); err != nil {
		return
	}
	log.Info("authenticated", "user", username, "addr", addr)

	if history, err := s.db.GetHistory(50); err == nil {
		for _, m := range history {
			sm := msg.NewServerMsg(m.ID, m.Sender, m.Text, m.Format, s.registry.Count(), s.registry.List())
			sm.TS = m.TS.UTC().Format(time.RFC3339)
			_ = s.sendJSON(conn, sm)
		}
	}

	s.broadcastSystem(fmt.Sprintf("%s joined", username), username)

	s.readLoop(conn, username, addr)
}

func (s *Server) readLoop(conn net.Conn, username, addr string) {
	limiter := s.rlmap.Get(addr)

	for {
		line, err := readLine(conn, s.cfg.MaxMsgBytes)
		if err != nil {
			if !isClosedErr(err) {
				log.Debug("read error", "user", username, "err", err)
			}
			return
		}

		t, err := msg.PeekType(line)
		if err != nil {
			log.Debug("unreadable message type", "user", username)
			continue
		}

		switch t {
		case msg.TypePing:
			_ = s.sendJSON(conn, msg.Pong{Type: msg.TypePong})

		case msg.TypeAdminCmd:
			var ac msg.AdminCmd
			if err := json.Unmarshal(line, &ac); err != nil {
				continue
			}
			if s.cfg.Admin == "" || username != s.cfg.Admin {
				_ = s.sendJSON(conn, msg.AdminRes{Type: msg.TypeAdminRes, Action: ac.Action, Data: "permission denied: not admin"})
				continue
			}
			if ac.Action == "invite" {
				code, err := s.ks.CreateEnrollCode()
				if err != nil {
					_ = s.sendJSON(conn, msg.AdminRes{Type: msg.TypeAdminRes, Action: "invite", Data: "error generating invite"})
				} else {
					log.Info("admin generated invite code", "admin", username)
					_ = s.sendJSON(conn, msg.AdminRes{Type: msg.TypeAdminRes, Action: "invite", Data: code})
				}
			} else {
				_ = s.sendJSON(conn, msg.AdminRes{Type: msg.TypeAdminRes, Action: ac.Action, Data: "unknown action"})
			}

		case msg.TypeMsg:
			if !limiter.Allow() {
				log.Warn("rate limit exceeded", "user", username, "addr", addr)
				s.sendErr(conn, "rate limit exceeded")
				continue
			}
			var cm msg.ClientMsg
			if err := json.Unmarshal(line, &cm); err != nil || cm.Text == "" {
				continue
			}

			id, err := s.db.SaveMessage(username, cm.Text, cm.Format)
			if err != nil {
				log.Error("failed to save message", "err", err)
			}

			out, err := msg.Marshal(msg.NewServerMsg(id, username, cm.Text, cm.Format, s.registry.Count(), s.registry.List()))
			if err != nil {
				continue
			}
			s.registry.Broadcast(out, "")
			log.Debug("broadcast", "from", username, "len", len(cm.Text))

		case msg.TypeHistoryReq:
			var hr msg.HistoryReq
			if err := json.Unmarshal(line, &hr); err != nil {
				continue
			}
			if hr.Limit <= 0 || hr.Limit > 100 {
				hr.Limit = 50
			}

			history, err := s.db.GetHistoryBefore(hr.BeforeID, hr.Limit)
			if err != nil {
				log.Error("history fetch error", "err", err)
				continue
			}

			res := msg.HistoryRes{Type: msg.TypeHistoryRes, Messages: make([]msg.ServerMsg, 0, len(history))}
			for _, m := range history {
				sm := msg.NewServerMsg(m.ID, m.Sender, m.Text, m.Format, s.registry.Count(), s.registry.List())
				sm.TS = m.TS.UTC().Format(time.RFC3339)
				res.Messages = append(res.Messages, sm)
			}
			_ = s.sendJSON(conn, res)

		default:
			log.Debug("unknown message type", "type", t, "user", username)
		}
	}
}

func (s *Server) broadcastSystem(text, exclude string) {
	out, err := msg.Marshal(msg.NewServerMsg(0, "*server*", text, "", s.registry.Count(), s.registry.List()))
	if err != nil {
		return
	}
	s.registry.Broadcast(out, exclude)
}
