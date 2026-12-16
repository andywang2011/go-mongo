# go-mongo

Thin, testable MongoDB client built on the official [mongo-driver v2](https://pkg.go.dev/go.mongodb.org/mongo-driver/v2).

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-mongo.svg)](https://pkg.go.dev/github.com/andywang2011/go-mongo)
[![test](https://github.com/andywang2011/go-mongo/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-mongo/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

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

Runnable examples are the `Example*` functions in `example_test.go`; they compile and run with the test suite and render on [pkg.go.dev](https://pkg.go.dev/github.com/andywang2011/go-mongo#pkg-examples).

## License

MIT — see [LICENSE](LICENSE).
