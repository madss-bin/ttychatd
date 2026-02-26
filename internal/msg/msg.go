package msg

import (
	"encoding/json"
	"time"
)

const (
	TypeChallenge  = "challenge"
	TypeAuth       = "auth"
	TypeAuthOK     = "auth_ok"
	TypeAuthFail   = "auth_fail"
	TypeMsg        = "msg"
	TypeErr        = "err"
	TypePing       = "ping"
	TypePong       = "pong"
	TypeEnroll     = "enroll"
	TypeAdminCmd   = "admin_cmd"
	TypeAdminRes   = "admin_res"
	TypeHistoryReq = "history_req"
	TypeHistoryRes = "history_res"
)

type Envelope struct {
	Type string `json:"type"`
}

type Challenge struct {
	Type  string `json:"type"`
	Nonce string `json:"nonce"`
}
type Auth struct {
	Type     string `json:"type"`
	PubKey   string `json:"pubkey"`
	Username string `json:"username"`
	Sig      string `json:"sig"`
}

type Enroll struct {
	Type       string `json:"type"`
	Username   string `json:"username"`
	PubKey     string `json:"pubkey"`
	InviteCode string `json:"invite_code"`
}

type AdminCmd struct {
	Type   string `json:"type"`
	Action string `json:"action"`
}

type AdminRes struct {
	Type   string `json:"type"`
	Action string `json:"action"`
	Data   string `json:"data"`
}

type HistoryReq struct {
	Type     string `json:"type"`
	BeforeID int64  `json:"before_id"`
	Limit    int    `json:"limit"`
}

type HistoryRes struct {
	Type     string      `json:"type"`
	Messages []ServerMsg `json:"messages"`
}

type AuthOK struct {
	Type string `json:"type"`
	User string `json:"user"`
}

type AuthFail struct {
	Type   string `json:"type"`
	Reason string `json:"reason"`
}
type ClientMsg struct {
	Type   string `json:"type"`
	Text   string `json:"text"`
	Format string `json:"format,omitempty"`
}

type ServerMsg struct {
	Type     string   `json:"type"`
	ID       int64    `json:"id"`
	From     string   `json:"from"`
	Text     string   `json:"text"`
	Format   string   `json:"format,omitempty"`
	TS       string   `json:"ts"`
	Users    int      `json:"users"`
	UserList []string `json:"user_list,omitempty"`
}
type ErrMsg struct {
	Type   string `json:"type"`
	Reason string `json:"reason"`
}

type Ping struct {
	Type string `json:"type"`
}
type Pong struct {
	Type string `json:"type"`
}

func NewChallenge(nonceB64 string) Challenge {
	return Challenge{Type: TypeChallenge, Nonce: nonceB64}
}
func NewAuthOK(user string) AuthOK {
	return AuthOK{Type: TypeAuthOK, User: user}
}

func NewAuthFail(reason string) AuthFail {
	return AuthFail{Type: TypeAuthFail, Reason: reason}
}
func NewServerMsg(id int64, from, text, format string, users int, userList []string) ServerMsg {
	return ServerMsg{
		Type:     TypeMsg,
		ID:       id,
		From:     from,
		Text:     text,
		Format:   format,
		TS:       time.Now().UTC().Format(time.RFC3339),
		Users:    users,
		UserList: userList,
	}
}

func NewErrMsg(reason string) ErrMsg {
	return ErrMsg{Type: TypeErr, Reason: reason}
}
func Marshal(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func PeekType(raw []byte) (string, error) {
	var e Envelope
	if err := json.Unmarshal(raw, &e); err != nil {
		return "", err
	}
	return e.Type, nil
}
