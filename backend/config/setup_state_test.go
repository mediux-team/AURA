package config

import "testing"

func TestIsSetUp(t *testing.T) {
	if DefaultConfig().IsSetUp() {
		t.Error("the default config should not count as set up")
	}
	cfg := DefaultConfig()
	cfg.MediaServer.URL = "http://plex:32400"
	if !cfg.IsSetUp() {
		t.Error("a config with a media server URL should count as set up")
	}
}
