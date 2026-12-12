package mongo_test

import (
	"context"
	"fmt"
	"time"

	"github.com/andywang2011/go-mongo"
)

// Replica set hosts with a tuned connection pool (needs a real cluster, so it
// is compiled but not run).
func ExampleNew_replicaSet() {
	cfg := mongo.Config{
		Addresses:       []string{"mongo1:27017", "mongo2:27017", "mongo3:27017"},
		ReplicaSet:      "rs0",
		Database:        "app",
		ReadPreference:  mongo.ReadPrimaryPreferred,
		MaxPoolSize:     100,
		MinPoolSize:     25,
		MaxConnIdleTime: 60 * time.Second,
	}
	if err := cfg.Validate(); err != nil {
		fmt.Println("invalid config:", err)
		return
	}
	client, err := mongo.New(context.Background(), cfg)
	if err != nil {
		fmt.Println("unavailable:", err)
		return
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = client.Close(ctx)
	}()
	if err := client.Ping(context.Background()); err != nil {
		fmt.Println("ping failed:", err)
		return
	}
	fmt.Println("connected to replica set", cfg.ReplicaSet)
}
