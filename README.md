# go-mongo

Thin, testable MongoDB client built on the official [mongo-driver v2](https://pkg.go.dev/go.mongodb.org/mongo-driver/v2).

## Install

```bash
go get github.com/andywang2011/go-mongo@latest
```

## Quick start

```go
import (
	"context"
	"fmt"

	"github.com/andywang2011/go-mongo"
)

cfg := mongo.ConfigDefault()
cfg.Database = "app"
cfg.Address = "127.0.0.1:65530"

client, err := mongo.New(context.Background(), cfg)
if err != nil {
	fmt.Println("unavailable")
	return
}
defer client.Close(context.Background())
fmt.Println("ok")
```

## Examples

Runnable, compile-checked examples live in the `example_test.go` files and render on pkg.go.dev: see `ExampleNew`, `ExampleNew_replicaSet` and the other `Example*` functions. Examples that need a live server are compiled but not run.

## License

MIT — see [LICENSE](LICENSE).
