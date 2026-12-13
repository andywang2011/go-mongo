package mongo

import (
	"strings"
	"testing"
)

func FuzzRedactedURI(f *testing.F) {
	for _, p := range []string{"s3cr3t-pass", "p@ss:w/ord?x#y", "%40%3A%2F-secret", "pässwörd-long"} {
		f.Add("u", p, "h1:27017", "db")
	}
	f.Fuzz(func(t *testing.T, user, pass, addr, db string) {
		cfg := Config{Address: addr, Username: user, Password: pass, Database: db}
		out := RedactedURI(cfg) // must not panic
		// Long, distinctive passwords must never survive redaction.
		if len(pass) >= 8 && !strings.Contains(addr, pass) && !strings.Contains(user, pass) && !strings.Contains(db, pass) &&
			!strings.Contains(strings.ToLower(redactedPassword+"mongodb://srv+?=&@:/"), strings.ToLower(pass)) &&
			strings.Contains(out, pass) {
			t.Fatalf("password leaked: %q in %q", pass, out)
		}
	})
}
