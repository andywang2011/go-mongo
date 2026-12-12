package mongo

import (
	"fmt"
	"strings"
	"testing"
)

func TestConfigStringMasksSecrets(t *testing.T) {
	c := Config{Address: "mongodb://app:uri-pw-9@h:27017/db", Addresses: []string{"mongodb://u:list-pw-3@h2:27017"}, Password: "s3cr3t-pw", TLSKey: "KEYPEM-xyz"}
	for _, got := range []string{c.String(), fmt.Sprintf("%v", c), fmt.Sprintf("%+v", c), fmt.Sprintf("%#v", c), fmt.Sprintf("%v", &c)} {
		for _, secret := range []string{"s3cr3t-pw", "uri-pw-9", "list-pw-3", "KEYPEM-xyz"} {
			if strings.Contains(got, secret) {
				t.Fatalf("secret %q leaked: %s", secret, got)
			}
		}
	}
}
