package logging

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"
)

// signalWriter tells when something was written
type signalWriter struct {
	mu      sync.Mutex
	out     bytes.Buffer
	written chan struct{}
}

func (w *signalWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.out.String()
}

func (w *signalWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	w.out.Write(p)
	w.mu.Unlock()
	select {
	case w.written <- struct{}{}:
	default:
	}
	return len(p), nil
}

func TestGoRecoversAPanic(t *testing.T) {
	file, _ := captureConsole(t)
	console := &signalWriter{written: make(chan struct{}, 2)}
	consoleOut = console
	Go("test", func() {
		panic("test panic")
	})
	// The run's line is printed last
	for !strings.Contains(console.String(), "[ERROR] test:") {
		select {
		case <-console.written:
		case <-time.After(5 * time.Second):
			t.Fatal("the panic wasn't written")
		}
	}
	// The file's line is written before the console's
	if !strings.Contains(file.String(), `"message":"test panic"`) {
		t.Errorf("file = %s", file.String())
	}
}
