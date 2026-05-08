package pop

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetParam_String(t *testing.T) {
	m := map[string]string{}
	SetParam(m, "k", "hello")
	assert.Equal(t, "hello", m["k"])
}

func TestSetParam_NilStringPtr(t *testing.T) {
	m := map[string]string{}
	SetParam(m, "k", (*string)(nil))
	_, ok := m["k"]
	assert.False(t, ok)
}

func TestSetParam_Int(t *testing.T) {
	m := map[string]string{}
	SetParam(m, "n", 42)
	assert.Equal(t, "42", m["n"])
}

func TestSetParam_IntPtr(t *testing.T) {
	m := map[string]string{}
	v := 99
	SetParam(m, "n", &v)
	assert.Equal(t, "99", m["n"])
}

func TestSetParam_Bool(t *testing.T) {
	m := map[string]string{}
	SetParam(m, "flag", true)
	assert.Equal(t, "true", m["flag"])
	SetParam(m, "flag2", false)
	assert.Equal(t, "false", m["flag2"])
}

func TestSetParam_Slice(t *testing.T) {
	m := map[string]string{}
	SetParam(m, "list", []int{1, 2, 3})
	assert.Equal(t, "[1,2,3]", m["list"])
}

func TestSetParam_NilInterface(t *testing.T) {
	m := map[string]string{}
	SetParam(m, "k", nil)
	_, ok := m["k"]
	assert.False(t, ok)
}

func TestSetParam_NilInt64Ptr(t *testing.T) {
	m := map[string]string{}
	SetParam(m, "k", (*int64)(nil))
	_, ok := m["k"]
	assert.False(t, ok)
}

func TestBaseRequest_Defaults(t *testing.T) {
	br := BaseRequest{}
	assert.Equal(t, "V1", br.GetVersion())
	assert.Equal(t, "JSON", br.GetDataType())
	assert.Equal(t, POST, br.GetHttpMethod())
	assert.Equal(t, PlatformOpen, br.GetPlatform())
	assert.Nil(t, br.GetFileItem())
	assert.Empty(t, br.GetHeaders())
	assert.Empty(t, br.GetTargetClientID())
	assert.Empty(t, br.GetPartnerID())
}

func TestBaseRequest_CustomPlatform(t *testing.T) {
	br := BaseRequest{Platform: PlatformArk}
	assert.Equal(t, PlatformArk, br.GetPlatform())
}

func TestBaseRequest_CustomHttpMethod(t *testing.T) {
	br := BaseRequest{HttpMethod: GET}
	assert.Equal(t, GET, br.GetHttpMethod())
}
