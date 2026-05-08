package pop

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildSignSource(t *testing.T) {
	params := map[string]string{
		"b_key": "b_val",
		"a_key": "a_val",
	}
	src := BuildSignSource(params, "secret")
	assert.Equal(t, "secreta_keya_valb_keyb_valsecret", src)
}

func TestSign_IsUpperHex32Chars(t *testing.T) {
	params := map[string]string{
		"client_id": "12345",
		"type":      "pdd.order.list.get",
	}
	sig := Sign(params, "secret")
	assert.Len(t, sig, 32)
	assert.Equal(t, strings.ToUpper(sig), sig)
	// Pre-image: "secret" + sorted(client_id=12345, type=pdd.order.list.get) + "secret"
	// = "secretclient_id12345typepdd.order.list.getsecret"
	assert.Equal(t, "8ADB38E6C5E1F21BC5EE69CC1261FD28", sig)
}

func TestSign_EmptyParams(t *testing.T) {
	// Empty params: MD5("secret" + "" + "secret") = MD5("secretsecret")
	sig := Sign(map[string]string{}, "secret")
	assert.Equal(t, "D98221BB33CB9193E00FC7AC1E0E02A9", sig)
}

func TestSign_EmptyClientSecret(t *testing.T) {
	// Empty clientSecret: MD5("" + "kv" + "") = MD5("kv")
	sig := Sign(map[string]string{"k": "v"}, "")
	assert.Equal(t, "82D09147453D572BC287F74AAD062CFA", sig)
}

func TestSign_BothEmpty(t *testing.T) {
	// Both empty: MD5("" + "" + "") = MD5("")
	sig := Sign(map[string]string{}, "")
	assert.Equal(t, "D41D8CD98F00B204E9800998ECF8427E", sig)
}

func TestCheckSign(t *testing.T) {
	params := map[string]string{"k": "v"}
	sig := Sign(params, "s")
	assert.True(t, CheckSign(params, "s", sig))
	assert.False(t, CheckSign(params, "s", "wrong"))
	// PDD server sends uppercase signatures; lowercase must be rejected
	assert.False(t, CheckSign(params, "s", strings.ToLower(sig)))
}
