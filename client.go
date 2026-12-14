package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// disconnectTimeout bounds cleanup Disconnect calls after a failed connect or ping.
var disconnectTimeout = 5 * time.Second

// connectMongo is replaced in tests; production uses defaultConnectMongo.
var connectMongo = defaultConnectMongo

// pingAfterConnect is replaced in tests to avoid a live server.
var pingAfterConnect = func(c *mongo.Client, ctx context.Context) error {
	return c.Ping(ctx, nil)
}

// defaultConnectMongo builds driver options and connects. mongo-driver v2's
// Connect takes no context (it does not block on the network); ctx bounds the
// subsequent ping and is honoured here only for early cancellation.
func defaultConnectMongo(ctx context.Context, cfg Config, tweaks ...func(*options.ClientOptions)) (*mongo.Client, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	opts, err := applyClientOptions(cfg)
	if err != nil {
		return nil, err
	}
	for _, f := range tweaks {
		if f != nil {
			f(opts)
		}
	}
	return mongo.Connect(opts)
}

// Option customises New.
type Option func(*newOptions)

type newOptions struct {
	tweaks []func(*options.ClientOptions)
}

// WithClientOptions lets the caller adjust the driver options after Config has
// been applied, for example to install a command monitor (logging, metrics,
// OpenTelemetry) or a pool monitor, without changing this library. Functions run
// in the order given. Do not use it to weaken the TLS settings from Config.
func WithClientOptions(fns ...func(*options.ClientOptions)) Option {
	return func(o *newOptions) { o.tweaks = append(o.tweaks, fns...) }
}

// New connects, pings, and returns a Client. Call Close on shutdown.
// ctx bounds the connect and ping (together with Config.ConnectTimeout).
func New(ctx context.Context, cfg Config, opts ...Option) (Client, error) { //nolint:contextcheck // a nil ctx from legacy callers is tolerated and replaced by Background
	if ctx == nil {
		ctx = context.Background()
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	var o newOptions
	for _, f := range opts {
		if f != nil {
			f(&o)
		}
	}

	cctx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()

	c, err := connectMongo(cctx, cfg, o.tweaks...)
	if err != nil {
		disconnectQuietly(c)
		return nil, scrubError("mongo connect", err, cfg)
	}
	if err := pingAfterConnect(c, cctx); err != nil {
		disconnectQuietly(c)
		return nil, scrubError("mongo ping", err, cfg)
	}
	return &Conn{
		client: c,
		cfg:    cfg,
		db:     c.Database(cfg.Database),
	}, nil
}

// disconnectQuietly releases a partially initialised client using a fresh
// bounded context, so cleanup still runs when the connect ctx has expired.
func disconnectQuietly(c *mongo.Client) {
	if c == nil {
		return
	}
	dctx, dcancel := context.WithTimeout(context.Background(), disconnectTimeout)
	defer dcancel()
	_ = c.Disconnect(dctx)
}

// Ping checks server reachability.
func (m *Conn) Ping(ctx context.Context) error {
	if m == nil {
		return ErrClosed
	}
	m.mu.RLock()
	c := m.client
	m.mu.RUnlock()
	if c == nil {
		return ErrClosed
	}
	if err := c.Ping(ctx, nil); err != nil {
		return fmt.Errorf("mongo ping: %w", err)
	}
	return nil
}

// RawClient returns the underlying driver client for advanced use.
func (m *Conn) RawClient() *mongo.Client {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.client
}

// Close disconnects from MongoDB. Safe on nil receiver and idempotent after first close.
func (m *Conn) Close(ctx context.Context) error { //nolint:contextcheck // a nil ctx from legacy callers is tolerated and replaced by Background
	if m == nil {
		return nil
	}
	m.mu.Lock()
	c := m.client
	m.client = nil
	m.db = nil
	m.mu.Unlock()
	if c == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, disconnectTimeout)
		defer cancel()
	}
	if err := c.Disconnect(ctx); err != nil {
		return fmt.Errorf("mongo close: %w", err)
	}
	return nil
}
