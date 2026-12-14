package mongo

import (
	"net"
	"net/url"
	"strings"
)

func isFullURI(s string) bool {
	return strings.HasPrefix(s, "mongodb://") || strings.HasPrefix(s, "mongodb+srv://")
}

func hostList(cfg Config) string {
	if isFullURI(cfg.Address) {
		return cfg.Address
	}
	if len(cfg.Addresses) > 0 {
		return strings.Join(cfg.Addresses, ",")
	}
	// An empty Address yields an empty host list: Validate rejects it, and BuildURI never
	// falls back to a local 127.0.0.1:27017 server.
	return cfg.Address
}

// uriInsecureTLS reports whether a full URI turns off certificate verification
// (tlsInsecure=true or tlsAllowInvalidCertificates=true).
func uriInsecureTLS(uri string) bool {
	_, rawQuery, ok := strings.Cut(uri, "?")
	if !ok {
		return false
	}
	q, _ := url.ParseQuery(rawQuery)
	for key, vals := range q {
		lk := strings.ToLower(key)
		if lk != "tlsinsecure" && lk != "tlsallowinvalidcertificates" {
			continue
		}
		for _, v := range vals {
			if strings.EqualFold(v, "true") {
				return true
			}
		}
	}
	return false
}

// uriHasUserInfo reports whether a full mongodb URI carries credentials.
func uriHasUserInfo(uri string) bool {
	_, rest, ok := strings.Cut(uri, "://")
	if !ok {
		return false
	}
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		rest = rest[:i]
	}
	return strings.Contains(rest, "@")
}

// uriTLSOn reports whether a full URI asks for TLS: mongodb+srv enables it by
// default, and tls=true / ssl=true enables it for mongodb://.
func uriTLSOn(uri string) bool {
	if strings.HasPrefix(uri, "mongodb+srv://") {
		_, q, _ := strings.Cut(uri, "?")
		vals, _ := url.ParseQuery(q)
		for k, v := range vals {
			if lk := strings.ToLower(k); (lk == "tls" || lk == "ssl") && len(v) > 0 && strings.EqualFold(v[len(v)-1], "false") {
				return false
			}
		}
		return true
	}
	_, q, _ := strings.Cut(uri, "?")
	vals, _ := url.ParseQuery(q)
	for k, v := range vals {
		if lk := strings.ToLower(k); (lk == "tls" || lk == "ssl") && len(v) > 0 && strings.EqualFold(v[len(v)-1], "true") {
			return true
		}
	}
	return false
}

// hostsOf lists the hosts (without ports) a config connects to.
func hostsOf(cfg Config) []string {
	var raw []string
	switch {
	case isFullURI(cfg.Address):
		_, rest, _ := strings.Cut(cfg.Address, "://")
		if i := strings.IndexAny(rest, "/?#"); i >= 0 {
			rest = rest[:i]
		}
		if at := strings.LastIndex(rest, "@"); at >= 0 {
			rest = rest[at+1:]
		}
		raw = strings.Split(rest, ",")
	case len(cfg.Addresses) > 0:
		raw = cfg.Addresses
	default:
		raw = []string{cfg.Address}
	}
	out := make([]string, 0, len(raw))
	for _, h := range raw {
		if host, _, err := net.SplitHostPort(h); err == nil {
			h = host
		}
		out = append(out, strings.Trim(h, "[]"))
	}
	return out
}

func isLoopbackHost(h string) bool {
	if h == "localhost" || strings.HasSuffix(h, ".sock") || strings.HasPrefix(h, "%2F") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// sendsCredentialsInClear reports a config that authenticates without TLS to a
// host other than this machine.
func (c Config) sendsCredentialsInClear() bool {
	creds := c.Username != ""
	if isFullURI(c.Address) {
		creds = uriHasUserInfo(c.Address)
		if uriTLSOn(c.Address) {
			return false
		}
	}
	if !creds || c.TLSEnable {
		return false
	}
	for _, h := range hostsOf(c) {
		if !isLoopbackHost(h) {
			return true
		}
	}
	return false
}

// BuildURI builds a MongoDB connection URI from cfg (call Validate first for
// defaults). The result contains the password: use RedactedURI for logs.
func BuildURI(cfg Config) string {
	if isFullURI(cfg.Address) {
		return cfg.Address
	}

	hosts := hostList(cfg)
	u := &url.URL{
		Scheme: "mongodb",
		Host:   hosts,
		Path:   "/" + cfg.Database,
	}

	if cfg.Username != "" {
		u.User = url.UserPassword(cfg.Username, cfg.Password)
	}

	q := url.Values{}
	if cfg.AuthSource != "" {
		q.Set("authSource", cfg.AuthSource)
	} else if cfg.Username != "" {
		q.Set("authSource", defaultAuthSource)
	}
	if cfg.ReplicaSet != "" {
		q.Set("replicaSet", cfg.ReplicaSet)
	}
	if cfg.ReadPreference != "" {
		q.Set("readPreference", cfg.ReadPreference)
	}
	if cfg.DirectConnection {
		q.Set("directConnection", "true")
	}
	if len(q) > 0 {
		u.RawQuery = q.Encode()
	}
	return u.String()
}

// redactedPassword replaces a password in log-safe URIs.
const redactedPassword = "xxxxx"

// RedactedURI returns BuildURI(cfg) with the password replaced by a placeholder, safe for logs.
func RedactedURI(cfg Config) string {
	return redactURIPassword(BuildURI(cfg))
}

// RedactedURI returns the connection URI with the password redacted.
func (c Config) RedactedURI() string {
	return RedactedURI(c)
}

// redactURIPassword masks the password in the userinfo section of a mongodb
// URI. It errs on the side of redacting: the userinfo is everything up to the
// last "@" before the query string, so a password holding an unescaped "/" or
// "#" is still hidden (over-redacting a malformed URI is harmless).
func redactURIPassword(uri string) string {
	schemeEnd := strings.Index(uri, "://")
	if schemeEnd < 0 {
		return uri
	}
	start := schemeEnd + len("://")
	rest := uri[start:]
	head := rest
	if q := strings.Index(head, "?"); q >= 0 {
		head = head[:q]
	}
	at := strings.LastIndex(head, "@")
	if at < 0 {
		return uri
	}
	userinfo := rest[:at]
	colon := strings.Index(userinfo, ":")
	if colon < 0 {
		return uri
	}
	return uri[:start] + userinfo[:colon] + ":" + redactedPassword + rest[at:]
}
