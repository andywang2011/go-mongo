package mongo

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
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

	// TLSEnable enables TLS when TLSCA is set (and optional client cert/key for mutual TLS).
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
	if c.TLSEnable {
		if c.TLSCA == "" {
			return fmt.Errorf("%w: TLSCA is required when TLSEnable is true", ErrInvalidConfig)
		}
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
	if !c.TLSEnable || c.TLSCA == "" {
		return nil, nil
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: c.TLSInsecureSkipVerify} //nolint:gosec // G402: explicit opt-in flag, documented dev/debug only
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(c.TLSCA)) {
		return nil, fmt.Errorf("mongo tls ca parse failed")
	}
	cfg.RootCAs = pool
	if c.TLSCert != "" && c.TLSKey != "" {
		cert, err := tls.X509KeyPair([]byte(c.TLSCert), []byte(c.TLSKey))
		if err != nil {
			return nil, fmt.Errorf("mongo tls client cert: %w", err)
		}
		cfg.Certificates = []tls.Certificate{cert}
	}
	return cfg, nil
}
