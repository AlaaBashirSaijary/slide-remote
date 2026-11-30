// Package server hosts the WebSocket endpoint the phone connects to.
package server

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"sync"

	"golang.org/x/time/rate"
	"nhooyr.io/websocket"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/keys"
	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

const keysPerSecond = 20

type Server struct {
	sender keys.KeySender
	token  string

	mu      sync.Mutex
	current *websocket.Conn
}

func New(sender keys.KeySender, token string) *Server {
	return &Server{sender: sender, token: token}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", s.serveWS)
	return mux
}

func reply(ctx context.Context, c *websocket.Conn, m protocol.Message) error {
	b, _ := json.Marshal(m)
	return c.Write(ctx, websocket.MessageText, b)
}

func errMsg(e string) protocol.Message { return protocol.Message{Type: "err", Error: e} }

func (s *Server) serveWS(w http.ResponseWriter, r *http.Request) {
	// The phone is not a browser; skip origin checks (LAN, token-authenticated).
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	c.SetReadLimit(protocol.MaxFrame)
	defer c.CloseNow()
	ctx := r.Context()

	authed := false
	limiter := rate.NewLimiter(keysPerSecond, keysPerSecond)

	for {
		_, data, err := c.Read(ctx)
		if err != nil {
			s.release(c)
			return
		}
		m, perr := protocol.Parse(data)
		if perr != nil {
			if reply(ctx, c, errMsg(perr.Error())) != nil {
				return
			}
			continue
		}
		switch m.Type {
		case "hello":
			if subtle.ConstantTimeCompare([]byte(m.Token), []byte(s.token)) != 1 {
				_ = reply(ctx, c, errMsg("bad token"))
				c.Close(websocket.StatusPolicyViolation, "bad token")
				return
			}
			s.replace(c)
			authed = true
			if reply(ctx, c, protocol.Message{Type: "ok"}) != nil {
				return
			}
		case "key":
			if !authed {
				if reply(ctx, c, errMsg("send hello first")) != nil {
					return
				}
				continue
			}
			if !limiter.Allow() {
				if reply(ctx, c, errMsg("rate limited")) != nil {
					return
				}
				continue
			}
			out := protocol.Message{Type: "ok"}
			if e := s.sender.Send(m.Action); e != nil {
				out = errMsg(e.Error())
			}
			if reply(ctx, c, out) != nil {
				return
			}
		}
	}
}

// replace makes c the only controller, closing any previous one.
func (s *Server) replace(c *websocket.Conn) {
	s.mu.Lock()
	old := s.current
	s.current = c
	s.mu.Unlock()
	if old != nil && old != c {
		go old.Close(websocket.StatusGoingAway, "replaced by new controller")
	}
}

func (s *Server) release(c *websocket.Conn) {
	s.mu.Lock()
	if s.current == c {
		s.current = nil
	}
	s.mu.Unlock()
}
