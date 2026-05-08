package pop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testRequest is a minimal request for tests
type testRequest struct {
	BaseRequest
	OrderID *int64
}

func (r *testRequest) GetType() string { return "pdd.test.api" }
func (r *testRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	SetParam(m, "order_id", r.OrderID)
	return m
}

func TestSyncInvoke_POST_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "1.0.0", r.Header.Get("Pdd-Sdk-Version"))
		assert.Equal(t, "GO", r.Header.Get("Pdd-Sdk-Type"))

		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "testid", body["client_id"])
		assert.Equal(t, "pdd.test.api", body["type"])
		assert.NotEmpty(t, body["sign"])

		json.NewEncoder(w).Encode(map[string]string{"request_id": "req-123"})
	}))
	defer srv.Close()

	withTestServer(srv.URL, func() {
		client := NewPopHttpClient("testid", "testsecret", nil)
		defer client.Destroy()

		req := &testRequest{OrderID: Int64Ptr(42)}
		var resp struct {
			RequestID string `json:"request_id"`
		}
		err := client.SyncInvoke(req, nil, &resp)
		require.NoError(t, err)
		assert.Equal(t, "req-123", resp.RequestID)
	})
}

func TestSyncInvoke_WithAccessToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		assert.Equal(t, "mytoken", body["access_token"])
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	withTestServer(srv.URL, func() {
		client := NewPopHttpClient("id", "secret", nil)
		defer client.Destroy()

		req := &testRequest{}
		token := "mytoken"
		var resp struct{}
		client.SyncInvoke(req, &token, &resp)
	})
}

func TestSyncInvoke_EmptyTokenTreatedAsNone(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		_, hasToken := body["access_token"]
		assert.False(t, hasToken, "empty string token should not be sent")
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	withTestServer(srv.URL, func() {
		client := NewPopHttpClient("id", "secret", nil)
		defer client.Destroy()

		req := &testRequest{}
		empty := ""
		var resp struct{}
		client.SyncInvoke(req, &empty, &resp)
	})
}

func TestSyncInvoke_NilTokenNotSent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		_, hasToken := body["access_token"]
		assert.False(t, hasToken, "nil token should not be sent")
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	withTestServer(srv.URL, func() {
		client := NewPopHttpClient("id", "secret", nil)
		defer client.Destroy()

		req := &testRequest{}
		var resp struct{}
		client.SyncInvoke(req, nil, &resp)
	})
}

// withTestServer temporarily overrides the PlatformOpen URL to point at the test server.
func withTestServer(serverURL string, fn func()) {
	orig := platformConfig[PlatformOpen]
	platformConfig[PlatformOpen] = platformURLs{primary: serverURL, backup: serverURL, path: ""}
	defer func() { platformConfig[PlatformOpen] = orig }()
	fn()
}
