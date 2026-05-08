package pop

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetAPIURL_DefaultPrimary(t *testing.T) {
	DisableBackupDomain()
	url := GetAPIURL(PlatformOpen)
	assert.Equal(t, "https://gw-api.pinduoduo.com/api/router", url)
}

func TestGetAPIURL_Backup(t *testing.T) {
	EnableBackupDomain()
	defer DisableBackupDomain()
	url := GetAPIURL(PlatformOpen)
	assert.Equal(t, "https://gw-api.yangkeduo.com/api/router", url)
}

func TestGetAPIURL_Platforms(t *testing.T) {
	DisableBackupDomain()
	assert.Equal(t, "https://mms.pinduoduo.com/api/router", GetAPIURL(PlatformArk))
	assert.Equal(t, "https://upload.pinduoduo.com/api/router", GetAPIURL(PlatformFile))
}

func TestGetAPIURL_UnknownPlatform(t *testing.T) {
	DisableBackupDomain()
	// Unknown platform falls back to PlatformOpen URL
	url := GetAPIURL(99)
	assert.Equal(t, "https://gw-api.pinduoduo.com/api/router", url)
}
