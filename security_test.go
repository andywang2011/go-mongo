package mongo

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestCredentialsWithoutTLSToRemoteHostAreRefused(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		ok   bool
	}{
		{"remote, user, no TLS", Config{Address: "db.example:27017", Database: "d", Username: "u", Password: "p"}, false},
		{"remote, user, TLS", Config{Address: "db.example:27017", Database: "d", Username: "u", Password: "p", TLSEnable: true}, true},
		{"remote, no user", Config{Address: "db.example:27017", Database: "d"}, true},
		{"loopback, user", Config{Address: "127.0.0.1:27017", Database: "d", Username: "u", Password: "p"}, true},
		{"localhost list, user", Config{Addresses: []string{"localhost:27017", "[::1]:27018"}, Database: "d", Username: "u", Password: "p"}, true},
		{"one remote in the list", Config{Addresses: []string{"localhost:27017", "db.example:27017"}, Database: "d", Username: "u", Password: "p"}, false},
		{"srv uri", Config{Address: "mongodb+srv://u:p@cluster.example/d", Database: "d"}, true},
		{"srv uri, tls=false", Config{Address: "mongodb+srv://u:p@cluster.example/d?tls=false", Database: "d"}, false},
		{"uri with tls=true", Config{Address: "mongodb://u:p@db.example/d?tls=true", Database: "d"}, true},
		{"uri without tls", Config{Address: "mongodb://u:p@db.example/d", Database: "d"}, false},
		{"allow insecure", Config{Address: "db.example:27017", Database: "d", Username: "u", Password: "p", AllowInsecure: true}, true},
	}
	for _, tc := range cases {
		cfg := tc.cfg
		err := cfg.Validate()
		if (err == nil) != tc.ok {
			t.Errorf("%s: err=%v, want ok=%v", tc.name, err, tc.ok)
		}
		if err != nil && !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s: %v is not ErrInvalidConfig", tc.name, err)
		}
	}
}

func TestPoolBoundsAndHalfSetClientCert(t *testing.T) {
	c := Config{Address: "h:1", Database: "d", MinPoolSize: 200, MaxPoolSize: 100}
	if err := c.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("min > max: %v", err)
	}
	c = Config{Address: "h:1", Database: "d", TLSEnable: true, TLSCert: "CERT"}
	if err := c.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("cert without key: %v", err)
	}
}

func TestConfigNeverPrintsSecretsInAnyLogFormat(t *testing.T) {
	c := Config{Address: "mongodb://app:uri-secret@db.example/d", Database: "d", Password: "pw-secret", TLSKey: "KEY-PEM"}
	var text, js strings.Builder
	slog.New(slog.NewTextHandler(&text, nil)).Info("c", "config", c)
	slog.New(slog.NewJSONHandler(&js, nil)).Info("c", "config", c)
	for _, out := range []string{fmt.Sprintf("%v %+v %#v", c, c, c), text.String(), js.String()} {
		for _, s := range []string{"uri-secret", "pw-secret", "KEY-PEM"} {
			if strings.Contains(out, s) {
				t.Fatalf("%q leaked: %s", s, out)
			}
		}
	}
}
