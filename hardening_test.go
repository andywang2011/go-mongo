package mongo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Driver errors can quote the URI; the password must not reach logs or API responses.
func TestNewScrubsCredentialsFromErrors(t *testing.T) {
	old := connectMongo
	t.Cleanup(func() { connectMongo = old })
	const pw = "s3cr/et#pw"
	cause := errors.New("bad uri mongodb://admin:" + pw + "@db.example/x and " + pw)
	connectMongo = func(context.Context, Config, ...func(*options.ClientOptions)) (*mongo.Client, error) {
		return nil, cause
	}
	cfg := validTestConfig()
	cfg.Username, cfg.Password, cfg.TLSEnable = "admin", pw, true
	_, err := New(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), pw) {
		t.Fatalf("password leaked: %v", err)
	}
	if !errors.Is(err, cause) {
		t.Fatal("the original error must stay reachable")
	}
}

// url.Parse rejects a password holding "/" or "#"; String must not fall back to the raw value.
func TestStringMasksUnparseableURIPassword(t *testing.T) {
	c := Config{Address: "mongodb://u:p/a#ss@db.example/d", Database: "d"}
	for _, out := range []string{c.String(), fmt.Sprintf("%#v", c), fmt.Sprintf("%+v", c)} {
		if strings.Contains(out, "p/a#ss") {
			t.Fatalf("password leaked: %s", out)
		}
	}
}

func TestWithClientOptionsRunsInOrder(t *testing.T) {
	old := connectMongo
	t.Cleanup(func() { connectMongo = old })
	var got []string
	connectMongo = func(_ context.Context, _ Config, tweaks ...func(*options.ClientOptions)) (*mongo.Client, error) {
		o := options.Client()
		for _, f := range tweaks {
			f(o)
		}
		got = append(got, fmt.Sprint(o.AppName != nil && *o.AppName == "second"))
		return nil, errors.New("stop")
	}
	_, _ = New(context.Background(), validTestConfig(),
		WithClientOptions(func(o *options.ClientOptions) { o.SetAppName("first") }),
		WithClientOptions(func(o *options.ClientOptions) { o.SetAppName("second") }),
		nil)
	if len(got) != 1 || got[0] != "true" {
		t.Fatalf("options not applied in order: %v", got)
	}
}

func TestCloseWithoutDeadlineStillCloses(t *testing.T) {
	c, err := mongo.Connect(options.Client().ApplyURI(BuildURI(validTestConfig())))
	if err != nil {
		t.Fatal(err)
	}
	conn := &Conn{client: c, db: c.Database("x")}
	if err := conn.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := conn.Close(context.Background()); err != nil {
		t.Fatalf("second Close must be a no-op: %v", err)
	}
}
