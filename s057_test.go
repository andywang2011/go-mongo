package mongo

import (
	"testing"
	"time"
)

func TestS057_Validate_SocketTimeoutDefault(t *testing.T) {
	cfg := Config{Address: "h:27017", Database: "app"}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.SocketTimeout != 30*time.Second {
		t.Fatalf("SocketTimeout = %v, want 30s default", cfg.SocketTimeout)
	}
	if got := ConfigDefault().SocketTimeout; got != 30*time.Second {
		t.Fatalf("ConfigDefault().SocketTimeout = %v, want 30s", got)
	}
	cfg = Config{Address: "h:27017", Database: "app", SocketTimeout: 2 * time.Second}
	if err := cfg.Validate(); err != nil || cfg.SocketTimeout != 2*time.Second {
		t.Fatalf("explicit SocketTimeout changed: %v err=%v", cfg.SocketTimeout, err)
	}
}

func TestS057_WTimeoutBecomesOperationTimeout(t *testing.T) {
	cfg := Config{Address: "h:27017", Database: "app", WriteConcern: &WriteConcernConfig{W: "majority", WTimeout: 1500 * time.Millisecond}}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.SocketTimeout != 1500*time.Millisecond {
		t.Fatalf("Validate: SocketTimeout = %v, want WTimeout 1.5s", cfg.SocketTimeout)
	}

	// applyClientOptions must not drop WTimeout even if Validate was not called.
	raw := Config{Address: "h:27017", Database: "app", MaxPoolSize: 1, WriteConcern: &WriteConcernConfig{W: "1", WTimeout: 2 * time.Second}}
	opts, err := applyClientOptions(raw)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Timeout == nil || *opts.Timeout != 2*time.Second {
		t.Fatalf("client Timeout = %v, want 2s from WTimeout", opts.Timeout)
	}

	// An explicit SocketTimeout wins.
	raw.SocketTimeout = 9 * time.Second
	opts, _ = applyClientOptions(raw)
	if opts.Timeout == nil || *opts.Timeout != 9*time.Second {
		t.Fatalf("client Timeout = %v, want explicit 9s", opts.Timeout)
	}
}
