package tunnel

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/codigate/agent/protocol"
)

// pqEdge is a TLS server that answers the upgrade and reports the negotiated key exchange.
func pqEdge(t *testing.T, curves []tls.CurveID, maxVersion uint16) (*httptest.Server, chan tls.ConnectionState) {
	states := make(chan tls.ConnectionState, 1)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		states <- *r.TLS
		w.Header().Set("Connection", "Upgrade")
		w.Header().Set("Upgrade", protocol.UpgradeToken)
		w.WriteHeader(http.StatusSwitchingProtocols)
	}))
	srv.TLS = &tls.Config{CurvePreferences: curves, MaxVersion: maxVersion}
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv, states
}

func pqClient(srv *httptest.Server) *Client {
	roots := srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	// A caller's config (like --edge-ca-file) must not weaken the key exchange.
	return &Client{EdgeURL: srv.URL, Token: "t", Version: "test", Logger: testLogger(),
		TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots, CurvePreferences: []tls.CurveID{tls.X25519}}}
}

func TestTunnelUsesHybridKeyExchange(t *testing.T) {
	srv, states := pqEdge(t, nil, 0)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := pqClient(srv).connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	st := <-states
	if st.Version != tls.VersionTLS13 || st.CurveID != tls.X25519MLKEM768 {
		t.Fatalf("version %x, key exchange %v: want TLS 1.3 with X25519MLKEM768", st.Version, st.CurveID)
	}
}

func TestTunnelRefusesClassicalEdge(t *testing.T) {
	for name, srv := range map[string]*httptest.Server{
		"x25519 only": func() *httptest.Server { s, _ := pqEdge(t, []tls.CurveID{tls.X25519, tls.CurveP256}, 0); return s }(),
		"tls 1.2":     func() *httptest.Server { s, _ := pqEdge(t, nil, tls.VersionTLS12); return s }(),
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if conn, _, err := pqClient(srv).connect(ctx); err == nil {
			conn.Close()
			t.Errorf("%s: the agent must not connect without the hybrid key exchange", name)
		}
		cancel()
	}
}
