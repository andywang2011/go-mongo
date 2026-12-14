package mongo

import (
	"errors"
	"net/url"
	"strings"
)

var (
	// ErrInvalidConfig indicates validation failed on Config.
	ErrInvalidConfig = errors.New("mongo: invalid config")
	// ErrClosed is returned by operations on a nil or already closed Conn.
	ErrClosed = errors.New("mongo: client is closed")
)

// scrubbedError carries an error message with credentials removed while keeping
// the original error reachable for errors.Is / errors.As.
type scrubbedError struct {
	msg string
	err error
}

func (e *scrubbedError) Error() string { return e.msg }
func (e *scrubbedError) Unwrap() error { return e.err }

// scrubError wraps err as "<op>: <message>" with the password and the URI
// credentials of cfg removed: driver errors can quote the URI they failed to
// parse or connect to, and error text ends up in logs and API responses.
func scrubError(op string, err error, cfg Config) error {
	msg := err.Error()
	if cfg.Password != "" {
		msg = strings.ReplaceAll(msg, cfg.Password, redactedPassword)
		if esc := url.QueryEscape(cfg.Password); esc != cfg.Password {
			msg = strings.ReplaceAll(msg, esc, redactedPassword)
		}
		if esc := url.PathEscape(cfg.Password); esc != cfg.Password {
			msg = strings.ReplaceAll(msg, esc, redactedPassword)
		}
	}
	if isFullURI(cfg.Address) {
		msg = strings.ReplaceAll(msg, cfg.Address, redactURIPassword(cfg.Address))
	}
	return &scrubbedError{msg: op + ": " + msg, err: err}
}
