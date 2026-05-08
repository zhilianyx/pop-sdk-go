package pop

import (
	"context"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

const (
	PlatformOpen = 0
	PlatformArk  = 1
	PlatformFile = 2
)

const (
	detectPeriod  = 5 * time.Second
	detectCount   = 5
	failThreshold = 0.6
)

type platformURLs struct {
	primary string
	backup  string
	path    string
}

var platformConfig = map[int]platformURLs{
	PlatformOpen: {
		primary: "https://gw-api.pinduoduo.com",
		backup:  "https://gw-api.yangkeduo.com",
		path:    "/api/router",
	},
	PlatformArk: {
		primary: "https://mms.pinduoduo.com",
		backup:  "https://mms.yangkeduo.com",
		path:    "/api/router",
	},
	PlatformFile: {
		primary: "https://upload.pinduoduo.com",
		backup:  "https://upload.yangkeduo.com",
		path:    "/api/router",
	},
}

var useBackup atomic.Bool

// GetAPIURL returns the API endpoint URL for the given platform.
func GetAPIURL(platform int) string {
	cfg, ok := platformConfig[platform]
	if !ok {
		cfg = platformConfig[PlatformOpen]
	}
	base := cfg.primary
	if useBackup.Load() {
		base = cfg.backup
	}
	return base + cfg.path
}

func EnableBackupDomain()  { useBackup.Store(true) }
func DisableBackupDomain() { useBackup.Store(false) }

var (
	switchCancel context.CancelFunc
	switchMu     sync.Mutex
)

// StartAutoDomainSwitch probes the primary domain every 5s and switches to
// backup if failure rate exceeds 60% over the last 5 probes.
func StartAutoDomainSwitch() {
	switchMu.Lock()
	defer switchMu.Unlock()
	if switchCancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	switchCancel = cancel
	go runDomainProbe(ctx)
}

// StopAutoDomainSwitch stops the background DNS probe goroutine.
func StopAutoDomainSwitch() {
	switchMu.Lock()
	defer switchMu.Unlock()
	if switchCancel != nil {
		switchCancel()
		switchCancel = nil
	}
}

func runDomainProbe(ctx context.Context) {
	ticker := time.NewTicker(detectPeriod)
	defer ticker.Stop()
	failures := 0
	total := 0
	client := &http.Client{Timeout: 3 * time.Second}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Probe the PlatformOpen primary; all platforms share the same domain switch
			// because pinduoduo.com and yangkeduo.com are functionally equivalent mirrors.
			resp, err := client.Get("https://gw-api.pinduoduo.com")
			if err == nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
			total++
			if err != nil {
				failures++
			}
			if total >= detectCount {
				if float64(failures)/float64(total) > failThreshold {
					EnableBackupDomain()
				} else {
					DisableBackupDomain()
				}
				failures, total = 0, 0
			}
		}
	}
}
