package mongo

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Read preference mode names for Config.ReadPreference.
const (
	ReadPrimary            = "primary"
	ReadPrimaryPreferred   = "primaryPreferred"
	ReadSecondary          = "secondary"
	ReadSecondaryPreferred = "secondaryPreferred"
	ReadNearest            = "nearest"
)

// WriteConcernConfig optional write concern (nil uses driver default).
type WriteConcernConfig struct {
	// W is the write acknowledgment (e.g. 1, "majority"). Empty defaults to 1 when J or WTimeout is set.
	W string
	// J requests journal acknowledgment.
	J bool
	// WTimeout cannot be set on the v2 driver's write concern. When Config.SocketTimeout is zero,
	// WTimeout is used as the client-side per-operation timeout instead; an explicit
	// SocketTimeout wins.
	WTimeout time.Duration
}

// Config holds MongoDB client settings (filled by the application, not the library).
type Config struct {
	// Address is host:port, comma-separated hosts, or a full mongodb:// / mongodb+srv:// URI.
	Address string
	// Addresses is an explicit host list; used when Address is not a full URI (overrides host part).
	Addresses []string

	// Username is embedded in the connection URI when set.
	Username string
	// Password is embedded in the connection URI when set.
	Password string
	// Database is the default database name (required).
	Database string
	// AuthSource is the authentication database (default "admin" when Username is set).
	AuthSource string

	// ReplicaSet sets the replicaSet query parameter.
	ReplicaSet string
	// ReadPreference is primary, primaryPreferred, secondary, secondaryPreferred, or nearest.
	ReadPreference string
	// DirectConnection sets directConnection=true (useful for single-node development).
	DirectConnection bool

	// WriteConcern optional write concern; nil keeps driver default.
	WriteConcern *WriteConcernConfig

	// MaxPoolSize is the maximum connections in the pool (default 100).
	MaxPoolSize uint64
	// MinPoolSize is the minimum warm connections in the pool.
	MinPoolSize uint64
	// MaxConnIdleTime closes idle connections after this duration.
	MaxConnIdleTime time.Duration
	// MaxConnecting limits connections being established concurrently.
	MaxConnecting uint64

	// ConnectTimeout is used for initial connect and ping.
	ConnectTimeout time.Duration
	// ServerSelectionTO is server selection timeout.
	ServerSelectionTO time.Duration
	// SocketTimeout bounds each operation client-side (mapped to the driver's
	// ClientOptions.Timeout in mongo-driver v2, which removed SocketTimeout).
	// Zero means WriteConcern.WTimeout when set, otherwise 30s after Validate.
	SocketTimeout time.Duration

	// AllowInsecure accepts credentials sent without TLS to a non-loopback
	// host. Without it such a config fails Validate: the user name and all
	// data would cross the network in clear text.
	AllowInsecure bool

	// TLSEnable turns TLS on. With TLSCA the server certificate is verified
	// against that CA; without it, against the system roots (Atlas and other
	// managed clusters). Optional client cert/key give mutual TLS.
	TLSEnable bool
	// TLSInsecureSkipVerify skips server certificate verification (dev/debug only).
	TLSInsecureSkipVerify bool
	// TLSCA is the CA PEM to verify the server certificate.
	TLSCA string
	// TLSCert is the client certificate PEM (mutual TLS).
	TLSCert string
	// TLSKey is the client private key PEM.
	TLSKey string
}

const (
	defaultMaxPoolSize       = 100
	defaultConnectTimeout    = 10 * time.Second
	defaultServerSelectionTO = 5 * time.Second
	defaultAuthSource        = "admin"
	defaultSocketTimeout     = 30 * time.Second
)

// ConfigDefault returns pool and timeout defaults only; Database and hosts must still be set before Validate.
func ConfigDefault() Config {
	return Config{
		MaxPoolSize:       defaultMaxPoolSize,
		ConnectTimeout:    defaultConnectTimeout,
		ServerSelectionTO: defaultServerSelectionTO,
		SocketTimeout:     defaultSocketTimeout,
	}
}

// Validate checks required fields and applies defaults.
func (c *Config) Validate() error {
	if c.Database == "" {
		return fmt.Errorf("%w: database is required", ErrInvalidConfig)
	}
	if err := c.validateAddress(); err != nil {
		return err
	}
	if c.MaxPoolSize == 0 {
		c.MaxPoolSize = defaultMaxPoolSize
	}
	if c.ConnectTimeout == 0 {
		c.ConnectTimeout = defaultConnectTimeout
	}
	if c.ServerSelectionTO == 0 {
		c.ServerSelectionTO = defaultServerSelectionTO
	}
	if c.SocketTimeout == 0 {
		// The driver has no wtimeout: a configured WTimeout becomes the per-operation timeout
		// instead of being dropped; otherwise fall back to a finite default.
		if c.WriteConcern != nil && c.WriteConcern.WTimeout > 0 {
			c.SocketTimeout = c.WriteConcern.WTimeout
		} else {
			c.SocketTimeout = defaultSocketTimeout
		}
	}
	if c.ReadPreference != "" {
		if _, err := parseReadPreference(c.ReadPreference); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidConfig, err)
		}
	}
	if c.WriteConcern != nil {
		if err := c.WriteConcern.validate(); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidConfig, err)
		}
	}
	if c.MinPoolSize > c.MaxPoolSize {
		return fmt.Errorf("%w: MinPoolSize %d exceeds MaxPoolSize %d", ErrInvalidConfig, c.MinPoolSize, c.MaxPoolSize)
	}
	if (c.TLSCert == "") != (c.TLSKey == "") {
		return fmt.Errorf("%w: TLSCert and TLSKey must be set together", ErrInvalidConfig)
	}
	if c.TLSEnable {
		if _, err := c.BuildTLS(); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidConfig, err)
		}
	}
	if !c.AllowInsecure && c.sendsCredentialsInClear() {
		return fmt.Errorf("%w: credentials without TLS to a remote host (set TLSEnable, use mongodb+srv:// or tls=true, or AllowInsecure on a trusted network)", ErrInvalidConfig)
	}
	return nil
}

// validateAddress enforces that a host is configured and that a full URI is not mixed with
// the structured connection fields, which BuildURI would silently ignore.
func (c *Config) validateAddress() error {
	if c.Address == "" && len(c.Addresses) == 0 {
		return fmt.Errorf("%w: address or addresses is required", ErrInvalidConfig)
	}
	if !isFullURI(c.Address) {
		return nil
	}
	var conflicts []string
	if c.Username != "" {
		conflicts = append(conflicts, "username")
	}
	if c.Password != "" {
		conflicts = append(conflicts, "password")
	}
	if c.AuthSource != "" {
		conflicts = append(conflicts, "auth_source")
	}
	if len(c.Addresses) > 0 {
		conflicts = append(conflicts, "addresses")
	}
	if len(conflicts) > 0 {
		return fmt.Errorf("%w: a full mongodb URI in address cannot be combined with %s; use one or the other",
			ErrInvalidConfig, strings.Join(conflicts, ", "))
	}
	if uriInsecureTLS(c.Address) && !c.TLSInsecureSkipVerify {
		return fmt.Errorf("%w: URI disables certificate verification (tlsInsecure/tlsAllowInvalidCertificates); set TLSInsecureSkipVerify to confirm",
			ErrInvalidConfig)
	}
	return nil
}

func (w *WriteConcernConfig) validate() error {
	if w == nil {
		return nil
	}
	if w.WTimeout < 0 {
		return fmt.Errorf("write concern wtimeout must not be negative")
	}
	acknowledged := true
	if w.W != "" && w.W != "majority" {
		n, err := strconv.Atoi(w.W)
		if err != nil {
			return fmt.Errorf("invalid write concern W %q", w.W)
		}
		if n < 0 {
			return fmt.Errorf("write concern W must not be negative")
		}
		acknowledged = n > 0
	}
	if !acknowledged && w.J {
		return fmt.Errorf("write concern W=0 cannot be combined with J")
	}
	return nil
}

// BuildTLS returns *tls.Config when TLS is enabled and CA material is present.
func (c Config) BuildTLS() (*tls.Config, error) {
	if !c.TLSEnable {
		return nil, nil
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: c.TLSInsecureSkipVerify} //nolint:gosec // G402: explicit opt-in flag, documented dev/debug only
	if c.TLSCA != "" {
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM([]byte(c.TLSCA)) {
			return nil, fmt.Errorf("mongo tls ca parse failed")
		}
		cfg.RootCAs = pool
	}
	if c.TLSCert != "" && c.TLSKey != "" {
		cert, err := tls.X509KeyPair([]byte(c.TLSCert), []byte(c.TLSKey))
		if err != nil {
			return nil, fmt.Errorf("mongo tls client cert: %w", err)
		}
		cfg.Certificates = []tls.Certificate{cert}
	}
	return cfg, nil
}

const redactedValue = "***"

// maskSecret returns "" for an empty secret and "***" otherwise.
func maskSecret(s string) string {
	if s == "" {
		return ""
	}
	return redactedValue
}

// maskURLCredentials hides the user info of a URL-shaped value; values that are
// not URLs with credentials are returned unchanged.
func maskURLCredentials(s string) string {
	if isFullURI(s) {
		// Hand-rolled on purpose: url.Parse rejects passwords holding "/" or "#",
		// and returning the input then would print the password.
		return redactURIPassword(s)
	}
	u, err := url.Parse(s)
	if err != nil || u.User == nil {
		return s
	}
	return u.Redacted()
}

func maskURLList(in []string) []string {
	if in == nil {
		return nil
	}
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = maskURLCredentials(s)
	}
	return out
}

// String formats the config for logs with secrets masked.
func (c Config) String() string {
	type plain Config // drops methods so Sprintf does not recurse
	p := plain(c)
	p.Password = maskSecret(p.Password)
	p.Address = maskURLCredentials(p.Address)
	p.Addresses = maskURLList(p.Addresses)
	p.TLSKey = maskSecret(p.TLSKey)
	return fmt.Sprintf("mongo.Config%+v", p)
}

// GoString makes %#v safe as well.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer so structured loggers, JSON handlers
// included, never print the password, the URI credentials or the TLS key.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }
