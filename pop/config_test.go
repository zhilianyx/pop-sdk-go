package pop

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	assert.Equal(t, 5*time.Second, cfg.ConnectionTimeout)
	assert.Equal(t, 5*time.Second, cfg.ResponseTimeout)
	assert.Equal(t, 50, cfg.MaxIdleConns)
	assert.Equal(t, 20, cfg.MaxConnsPerHost)
	assert.Equal(t, "", cfg.ProxyURL)
}

func TestApplyDefaults_CapsTimeouts(t *testing.T) {
	cfg := &HttpClientConfig{
		ConnectionTimeout: 10 * time.Second,
		ResponseTimeout:   10 * time.Second,
	}
	cfg.applyDefaults()
	assert.Equal(t, 5*time.Second, cfg.ConnectionTimeout)
	assert.Equal(t, 5*time.Second, cfg.ResponseTimeout)
}

func TestApplyDefaults_FillsZeroValues(t *testing.T) {
	cfg := &HttpClientConfig{}
	cfg.applyDefaults()
	assert.Equal(t, 5*time.Second, cfg.ConnectionTimeout)
	assert.Equal(t, 5*time.Second, cfg.ResponseTimeout)
	assert.Equal(t, 50, cfg.MaxIdleConns)
	assert.Equal(t, 20, cfg.MaxConnsPerHost)
}

func TestApplyDefaults_PreservesValidValues(t *testing.T) {
	cfg := &HttpClientConfig{
		ConnectionTimeout: 2 * time.Second,
		ResponseTimeout:   3 * time.Second,
		MaxIdleConns:      10,
		MaxConnsPerHost:   5,
		ProxyURL:          "http://proxy:8080",
	}
	cfg.applyDefaults()
	assert.Equal(t, 2*time.Second, cfg.ConnectionTimeout)
	assert.Equal(t, 3*time.Second, cfg.ResponseTimeout)
	assert.Equal(t, 10, cfg.MaxIdleConns)
	assert.Equal(t, 5, cfg.MaxConnsPerHost)
	assert.Equal(t, "http://proxy:8080", cfg.ProxyURL)
}
