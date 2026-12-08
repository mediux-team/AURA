package logging

import (
	"bytes"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestSetLogKeepWhileLogging(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 200 {
			LOGGER.Info().Msg("test")
		}
	})
	for i := range 50 {
		SetLogKeepDays(i%5 + 1)
		SetLogKeepFiles(i%3 + 1)
	}
	wg.Wait()

	SetLogKeepDays(10)
	SetLogKeepFiles(20)
	if logFile.file.MaxAge != 10 || logFile.file.MaxBackups != 20 {
		t.Errorf("MaxAge %d, MaxBackups %d, want 10 and 20", logFile.file.MaxAge, logFile.file.MaxBackups)
	}

	// 0 keeps the current value
	SetLogKeepDays(0)
	if logFile.file.MaxAge != 10 {
		t.Errorf("MaxAge %d, want 10", logFile.file.MaxAge)
	}
}

func TestClearLogFileStartsAtTheTop(t *testing.T) {
	if _, err := logFile.Write([]byte(strings.Repeat("x", 4096) + "\n")); err != nil {
		t.Fatal(err)
	}
	if err := ClearLogFile(); err != nil {
		t.Fatal(err)
	}
	if _, err := logFile.Write([]byte("after\n")); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(LogFilePath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte{0}) || !strings.Contains(string(data), "after") || len(data) > 1024 {
		t.Errorf("the file has %d bytes after clearing, zero bytes: %v", len(data), bytes.Contains(data, []byte{0}))
	}
}
