package pop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerate_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "pdd.pop.auth.token.create", body["type"])
		assert.Equal(t, "mycode", body["code"])

		json.NewEncoder(w).Encode(map[string]any{
			"pop_auth_token_create_response": map[string]any{
				"access_token":  "tok123",
				"expires_at":    int64(9999999999),
				"refresh_token": "ref456",
				"owner_id":      int64(11111),
			},
		})
	}))
	defer srv.Close()

	withTestServer(srv.URL, func() {
		c := NewPopAccessTokenClient("id", "secret")
		defer c.Destroy()
		resp, err := c.Generate("mycode")
		require.NoError(t, err)
		assert.Equal(t, "tok123", resp.AccessToken)
		assert.Equal(t, "ref456", resp.RefreshToken)
	})
}

func TestRefresh_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "pdd.pop.auth.token.refresh", body["type"])
		assert.Equal(t, "myrefresh", body["refresh_token"])

		json.NewEncoder(w).Encode(map[string]any{
			"pop_auth_token_refresh_response": map[string]any{
				"access_token":  "newtok",
				"refresh_token": "newref",
			},
		})
	}))
	defer srv.Close()

	withTestServer(srv.URL, func() {
		c := NewPopAccessTokenClient("id", "secret")
		defer c.Destroy()
		resp, err := c.Refresh("myrefresh")
		require.NoError(t, err)
		assert.Equal(t, "newtok", resp.AccessToken)
		assert.Equal(t, "newref", resp.RefreshToken)
	})
}
