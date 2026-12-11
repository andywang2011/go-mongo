package mongo

import (
	"errors"
	"strings"
	"testing"
)

func TestS056_Validate_FullURIConflictsWithStructFields(t *testing.T) {
	base := func() Config {
		return Config{Address: "mongodb+srv://olduser:old-pass@cluster.example.net/other", Database: "app"}
	}
	cases := map[string]func(*Config){
		"username":   func(c *Config) { c.Username = "newuser" },
		"password":   func(c *Config) { c.Password = "rotated-pass" },
		"authSource": func(c *Config) { c.AuthSource = "admin" },
		"addresses":  func(c *Config) { c.Addresses = []string{"h:27017"} },
	}
	for name, mut := range cases {
		cfg := base()
		mut(&cfg)
		if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s: Validate = %v, want ErrInvalidConfig", name, err)
		}
	}
	cfg := base()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("full URI alone rejected: %v", err)
	}
}

func TestS056_Validate_ErrorDoesNotLeakPassword(t *testing.T) {
	cfg := Config{Address: "mongodb://u:uri-pass@h/db", Username: "x", Password: "struct-pass", Database: "app"}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), "uri-pass") || strings.Contains(err.Error(), "struct-pass") {
		t.Fatalf("password in error: %v", err)
	}
}

func TestS056_Validate_EmptyAddressIsRejected(t *testing.T) {
	cfg := Config{Database: "app"}
	if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("Validate = %v, want ErrInvalidConfig", err)
	}
	if got := BuildURI(Config{Database: "app"}); strings.Contains(got, "127.0.0.1") {
		t.Fatalf("BuildURI fell back to localhost: %s", got)
	}
	cfg = Config{Database: "app", Addresses: []string{"h:27017"}}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("addresses list rejected: %v", err)
	}
	cfg = Config{Database: "app", Address: "h:27017"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("address rejected: %v", err)
	}
}

func TestS056_Validate_TLSInsecureInURIRequiresFlag(t *testing.T) {
	for _, q := range []string{"tlsInsecure=true", "tlsinsecure=TRUE", "tlsAllowInvalidCertificates=true", "retryWrites=true&tlsInsecure=true"} {
		cfg := Config{Address: "mongodb://h:27017/db?" + q, Database: "db"}
		if err := cfg.Validate(); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s: Validate = %v, want ErrInvalidConfig", q, err)
		}
		cfg.TLSInsecureSkipVerify = true
		if err := cfg.Validate(); err != nil {
			t.Errorf("%s with TLSInsecureSkipVerify: %v", q, err)
		}
	}
	cfg := Config{Address: "mongodb://h:27017/db?tlsInsecure=false&retryWrites=true", Database: "db"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("tlsInsecure=false rejected: %v", err)
	}
}
