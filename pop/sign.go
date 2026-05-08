package pop

import (
	"crypto/md5"
	"fmt"
	"sort"
	"strings"
)

// BuildSignSource sorts params by key and wraps with clientSecret on both sides.
// Java equivalent: SignUtils.buildSignSource
func BuildSignSource(params map[string]string, clientSecret string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	b.WriteString(clientSecret)
	for _, k := range keys {
		b.WriteString(k)
		b.WriteString(params[k])
	}
	b.WriteString(clientSecret)
	return b.String()
}

// Sign computes the MD5 signature in uppercase hex.
// Java equivalent: SignUtils.sign
func Sign(params map[string]string, clientSecret string) string {
	src := BuildSignSource(params, clientSecret)
	h := md5.Sum([]byte(src))
	return strings.ToUpper(fmt.Sprintf("%x", h))
}

// CheckSign verifies a signature matches the expected value.
func CheckSign(params map[string]string, clientSecret, sign string) bool {
	return Sign(params, clientSecret) == sign
}
