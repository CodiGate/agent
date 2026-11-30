package tunnel

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/yamux"

	"github.com/codigate/agent/protocol"
)

// listEdge is a fake edge with an id that answers with a Codigate-Edges list.
func listEdge(t *testing.T, id string, list *atomic.Value) (*httptest.Server, chan *yamux.Session) {
	sessions := make(chan *yamux.Session, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		conn, brw, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		extra := ""
		if l, _ := list.Load().(string); l != "-" {
			extra = protocol.HeaderEdges + ": " + l + "\r\n"
		}
		fmt.Fprintf(brw, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: %s\r\n%s: %s\r\n%s\r\n",
			protocol.UpgradeToken, protocol.HeaderEdgeID, id, extra)
		brw.Flush()
		s, err := yamux.Client(conn, protocol.YamuxConfig())
		if err != nil {
			t.Error(err)
			return
		}
		sessions <- s
	}))
	t.Cleanup(srv.Close)
	return srv, sessions
}

func TestFollowsTheEdgeList(t *testing.T) {
	var list atomic.Value
	list.Store("e1=http://e1.connect.test, e2=http://e2.connect.test, evil=http://evil.test, deep=http://a.b.connect.test, tls=https://e3.connect.test")
	e1, s1 := listEdge(t, "e1", &list)
	e2, s2 := listEdge(t, "e2", &list)
	addrs := map[string]string{"connect.test": e1.Listener.Addr().String(), "e1.connect.test": e1.Listener.Addr().String(), "e2.connect.test": e2.Listener.Addr().String()}
	var mu sync.Mutex
	var dialed []string
	c := &Client{
		EdgeURL: "http://connect.test", Token: "tok", Version: "test", Logger: testLogger(),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) }),
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, _, _ := net.SplitHostPort(addr)
			mu.Lock()
			dialed = append(dialed, host)
			mu.Unlock()
			if a, ok := addrs[host]; ok {
				return (&net.Dialer{}).DialContext(ctx, network, a)
			}
			return nil, fmt.Errorf("unknown host %s", host)
		},
		MinBackoff: 10 * time.Millisecond, MaxBackoff: 50 * time.Millisecond,
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { c.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })

	wait := func(ch chan *yamux.Session, what string) *yamux.Session {
		t.Helper()
		select {
		case s := <-ch:
			return s
		case <-time.After(5 * time.Second):
			t.Fatalf("no session on %s", what)
			return nil
		}
	}
	primary := wait(s1, "e1 (configured)")
	extra := wait(s2, "e2 (from the list)")
	if resp := get(t, extra, "app.example.com", "/"); resp.StatusCode != http.StatusTeapot {
		t.Fatalf("through the extra edge: %d", resp.StatusCode)
	}
	select {
	case <-s1:
		t.Fatal("the connected edge got a second session")
	case <-time.After(200 * time.Millisecond):
	}
	mu.Lock()
	for _, h := range dialed {
		if h != "connect.test" && h != "e2.connect.test" {
			t.Errorf("dialed %s, which is not a followable edge", h)
		}
	}
	mu.Unlock()

	// An edge that left the list is dropped at the next connect.
	list.Store("e1=http://e1.connect.test")
	primary.Close()
	primary = wait(s1, "e1 after reconnect")
	select {
	case <-extra.CloseChan():
	case <-time.After(5 * time.Second):
		t.Fatal("session to e2 was not closed after it left the list")
	}

	// Without the header (an older edge) the extra sessions stay as they are.
	list.Store("e1=http://e1.connect.test, e2=http://e2.connect.test")
	primary.Close()
	primary = wait(s1, "e1 after reconnect")
	extra = wait(s2, "e2 back on the list")
	list.Store("-")
	primary.Close()
	wait(s1, "e1 after reconnect")
	select {
	case <-extra.CloseChan():
		t.Fatal("session to e2 closed after a connect without a list")
	case <-time.After(300 * time.Millisecond):
	}
}

func TestFollowable(t *testing.T) {
	c := &Client{EdgeURL: "https://connect.codigate.nl"}
	for raw, want := range map[string]bool{
		"https://edge-2.connect.codigate.nl":      true,
		"https://EDGE-2.connect.codigate.nl":      true,
		"http://edge-2.connect.codigate.nl":       false,
		"https://edge-2.connect.codigate.nl:8443": false,
		"https://connect.codigate.nl.evil.test":   false,
		"https://evilconnect.codigate.nl":         false,
		"https://a.b.connect.codigate.nl":         false,
		"https://app.codigate.nl":                 false,
		"https://u:p@edge-2.connect.codigate.nl":  false,
		"not a url":                               false,
	} {
		if got := c.followable(raw); got != want {
			t.Errorf("followable(%q) = %v, want %v", raw, got, want)
		}
	}
}
