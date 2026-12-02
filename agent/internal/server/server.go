// Package server hosts the WebSocket endpoint the phone connects to.
package server

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
	"nhooyr.io/websocket"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/apps"
	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/keys"
	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/screen"
)

const keysPerSecond = 20

type Server struct {
	sender keys.KeySender
	token  string
	screen screen.Screen
	apps   apps.Launcher
	every  time.Duration

	mu      sync.Mutex
	current *websocket.Conn
}

type Option func(*Server)

// WithScreen enables screen mirroring and tap-to-click.
func WithScreen(sc screen.Screen) Option { return func(s *Server) { s.screen = sc } }

// WithLauncher enables listing and opening installed programs.
func WithLauncher(l apps.Launcher) Option { return func(s *Server) { s.apps = l } }

// WithFrameInterval sets the time between mirror frames (default 250ms).
func WithFrameInterval(d time.Duration) Option { return func(s *Server) { s.every = d } }

func New(sender keys.KeySender, token string, opts ...Option) *Server {
	s := &Server{sender: sender, token: token, every: 250 * time.Millisecond}
	for _, o := range opts {
		o(s)
	}
	return s
}

const (
	frameWidth   = 800
	frameQuality = 60
)

// mirror streams JPEG frames as binary messages until ctx ends.
func (s *Server) mirror(ctx context.Context, c *websocket.Conn) {
	t := time.NewTicker(s.every)
	defer t.Stop()
	var last []byte
	for {
		img, err := s.screen.Capture()
		if err != nil {
			_ = reply(ctx, c, errMsg(err.Error()))
			return
		}
		b, err := screen.EncodeFrame(img, frameWidth, frameQuality)
		if err != nil {
			_ = reply(ctx, c, errMsg(err.Error()))
			return
		}
		if !bytes.Equal(b, last) { // skip unchanged screens
			last = b
			if c.Write(ctx, websocket.MessageBinary, b) != nil {
				return
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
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
	var mc mirrorCtl
	defer mc.stop()
	limiter := rate.NewLimiter(keysPerSecond, keysPerSecond)
	launchLimiter := rate.NewLimiter(rate.Every(500*time.Millisecond), 3)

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
		case "tap":
			out := protocol.Message{Type: "ok"}
			switch {
			case !authed:
				out = errMsg("send hello first")
			case s.screen == nil:
				out = errMsg("screen control not available")
			case !limiter.Allow():
				out = errMsg("rate limited")
			default:
				if e := s.screen.Click(*m.X, *m.Y); e != nil {
					out = errMsg(e.Error())
				}
			}
			if reply(ctx, c, out) != nil {
				return
			}
		case "goto":
			out := protocol.Message{Type: "ok"}
			switch {
			case !authed:
				out = errMsg("send hello first")
			case !limiter.Allow():
				out = errMsg("rate limited")
			default:
				for _, a := range keys.GotoActions(*m.N) {
					if e := s.sender.Send(a); e != nil {
						out = errMsg(e.Error())
						break
					}
				}
			}
			if reply(ctx, c, out) != nil {
				return
			}
		case "apps":
			var out protocol.Message
			switch {
			case !authed:
				out = errMsg("send hello first")
			case s.apps == nil:
				out = errMsg("app launcher not available")
			default:
				list, e := s.apps.List()
				if e != nil {
					out = errMsg(e.Error())
				} else {
					out = protocol.Message{Type: "apps", Apps: list}
				}
			}
			if reply(ctx, c, out) != nil {
				return
			}
		case "launch":
			out := protocol.Message{Type: "ok"}
			switch {
			case !authed:
				out = errMsg("send hello first")
			case s.apps == nil:
				out = errMsg("app launcher not available")
			case !launchLimiter.Allow():
				out = errMsg("rate limited")
			default:
				if e := s.apps.Launch(m.ID); e != nil {
					out = errMsg(e.Error())
				}
			}
			if reply(ctx, c, out) != nil {
				return
			}
		case "mirror":
			out := protocol.Message{Type: "ok"}
			switch {
			case !authed:
				out = errMsg("send hello first")
			case s.screen == nil:
				out = errMsg("screen mirroring not available")
			}
			if reply(ctx, c, out) != nil {
				return
			}
			mc.stop() // restart cleanly on every request
			if out.Type == "ok" && *m.On {
				mc.start(ctx, func(mctx context.Context) { s.mirror(mctx, c) })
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

// mirrorCtl owns the running mirror goroutine of one connection.
type mirrorCtl struct{ cancel context.CancelFunc }

func (m *mirrorCtl) start(parent context.Context, run func(context.Context)) {
	ctx, cancel := context.WithCancel(parent)
	m.cancel = cancel
	go run(ctx)
}

func (m *mirrorCtl) stop() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
}
