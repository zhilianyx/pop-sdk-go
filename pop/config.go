package pop

import "time"

const (
	maxConnectionTimeout   = 5 * time.Second
	maxResponseTimeout     = 5 * time.Second
	defaultMaxIdleConns    = 50
	defaultMaxConnsPerHost = 20
)

// HttpClientConfig configures the underlying HTTP transport.
// Timeouts are capped at 5s to match the Java SDK behavior.
type HttpClientConfig struct {
	ConnectionTimeout time.Duration
	ResponseTimeout   time.Duration
	MaxIdleConns      int
	MaxConnsPerHost   int
	ProxyURL          string
}

// DefaultConfig returns a config with Java SDK-equivalent defaults.
func DefaultConfig() *HttpClientConfig {
	return &HttpClientConfig{
		ConnectionTimeout: maxConnectionTimeout,
		ResponseTimeout:   maxResponseTimeout,
		MaxIdleConns:      defaultMaxIdleConns,
		MaxConnsPerHost:   defaultMaxConnsPerHost,
	}
}

// applyDefaults fills zero values and enforces caps.
func (c *HttpClientConfig) applyDefaults() {
	if c.ConnectionTimeout <= 0 || c.ConnectionTimeout > maxConnectionTimeout {
		c.ConnectionTimeout = maxConnectionTimeout
	}
	if c.ResponseTimeout <= 0 || c.ResponseTimeout > maxResponseTimeout {
		c.ResponseTimeout = maxResponseTimeout
	}
	if c.MaxIdleConns <= 0 {
		c.MaxIdleConns = defaultMaxIdleConns
	}
	if c.MaxConnsPerHost <= 0 {
		c.MaxConnsPerHost = defaultMaxConnsPerHost
	}
}
