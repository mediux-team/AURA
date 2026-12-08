package autodownload

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// testPlexServer is a stand-in for Plex's websocket. serve runs on each connection.
func testPlexServer(t *testing.T, serve func(conn *websocket.Conn)) *websocket.Conn {
	t.Helper()
	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		serve(conn)
	}))
	t.Cleanup(server.Close)
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

// shortPlexTimeouts makes the read timeout and ping interval short for a test
func shortPlexTimeouts(t *testing.T, readTimeout, pingInterval time.Duration) {
	t.Helper()
	previousRead, previousPing := plexReadTimeout, plexPingInterval
	t.Cleanup(func() { plexReadTimeout, plexPingInterval = previousRead, previousPing })
	plexReadTimeout, plexPingInterval = readTimeout, pingInterval
}

// startListening runs listenPlex, and gives its error once it returns
func startListening(conn *websocket.Conn, stop chan struct{}) <-chan error {
	result := make(chan error, 1)
	go func() { result <- listenPlex(conn, stop, func([]byte) {}) }()
	return result
}

// stillListening fails when listenPlex returned within wait, then stops it
func stillListening(t *testing.T, result <-chan error, stop chan struct{}, wait time.Duration) {
	t.Helper()
	select {
	case err := <-result:
		t.Fatalf("listener stopped on a quiet connection: %v", err)
	case <-time.After(wait):
	}
	close(stop)
	select {
	case err := <-result:
		if err != nil {
			t.Errorf("stopping returned %v, want nil", err)
		}
	case <-time.After(time.Second):
		t.Fatal("listener didn't stop when asked")
	}
}

func TestPlexListenerStaysOnWhenPlexAnswersPings(t *testing.T) {
	shortPlexTimeouts(t, 200*time.Millisecond, 50*time.Millisecond)
	// Plex sends nothing, but reading answers aura's pings
	conn := testPlexServer(t, func(conn *websocket.Conn) {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	})
	stop := make(chan struct{})
	stillListening(t, startListening(conn, stop), stop, 700*time.Millisecond)
}

func TestPlexListenerStaysOnWhenPlexPings(t *testing.T) {
	// aura doesn't ping, only Plex does
	shortPlexTimeouts(t, 200*time.Millisecond, time.Hour)
	serverDone := make(chan struct{})
	t.Cleanup(func() { close(serverDone) })
	conn := testPlexServer(t, func(conn *websocket.Conn) {
		go func() {
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		}()
		ticker := time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-serverDone:
				return
			case <-ticker.C:
				if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(time.Second)); err != nil {
					return
				}
			}
		}
	})
	stop := make(chan struct{})
	stillListening(t, startListening(conn, stop), stop, 700*time.Millisecond)
}

func TestPlexListenerDropsADeadConnection(t *testing.T) {
	shortPlexTimeouts(t, 200*time.Millisecond, 50*time.Millisecond)
	// Plex neither sends nor reads, so aura's pings go unanswered
	serverDone := make(chan struct{})
	t.Cleanup(func() { close(serverDone) })
	conn := testPlexServer(t, func(*websocket.Conn) { <-serverDone })
	stop := make(chan struct{})
	defer close(stop)
	select {
	case err := <-startListening(conn, stop):
		if err == nil || !strings.Contains(err.Error(), "timeout") {
			t.Errorf("got %v, want a timeout", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("listener kept a dead connection")
	}
}
