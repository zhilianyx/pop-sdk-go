package pop

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// HttpMethod is either GET or POST.
type HttpMethod string

const (
	GET  HttpMethod = "GET"
	POST HttpMethod = "POST"
)

// FileItem describes a file to upload via multipart form.
type FileItem struct {
	FileName string
	FilePath string
}

// PopBaseRequest is the interface every API request must implement.
type PopBaseRequest interface {
	GetVersion() string
	GetDataType() string
	GetType() string        // API method name, e.g. "pdd.order.list.get"
	GetPlatform() int       // PlatformOpen / PlatformArk / PlatformFile
	GetHttpMethod() HttpMethod
	GetUserParams() map[string]string
	GetFileItem() *FileItem // nil when no file upload
	GetHeaders() map[string]string
	GetTargetClientID() string
	GetPartnerID() string
}

// BaseRequest provides default implementations of the non-request-specific
// PopBaseRequest methods. Embed by value in generated request structs.
type BaseRequest struct {
	Platform   int
	HttpMethod HttpMethod
}

func (b *BaseRequest) GetVersion() string  { return "V1" }
func (b *BaseRequest) GetDataType() string { return "JSON" }
func (b *BaseRequest) GetPlatform() int    { return b.Platform }

func (b *BaseRequest) GetHttpMethod() HttpMethod {
	if b.HttpMethod == "" {
		return POST
	}
	return b.HttpMethod
}

func (b *BaseRequest) GetFileItem() *FileItem        { return nil }
func (b *BaseRequest) GetHeaders() map[string]string { return nil }
func (b *BaseRequest) GetTargetClientID() string     { return "" }
func (b *BaseRequest) GetPartnerID() string          { return "" }

// SetParam serializes val into m[key].
// Nil pointers and nil interfaces are silently skipped.
// Scalars (bool, int*, float*, string) are formatted as strings.
// All other types (slices, structs) are JSON-marshaled.
func SetParam(m map[string]string, key string, val any) {
	if val == nil {
		return
	}
	rv := reflect.ValueOf(val)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
		val = rv.Interface()
	}
	switch v := val.(type) {
	case string:
		m[key] = v
	case bool:
		if v {
			m[key] = "true"
		} else {
			m[key] = "false"
		}
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		m[key] = fmt.Sprintf("%v", v)
	default:
		b, err := json.Marshal(val)
		if err == nil {
			m[key] = string(b)
		}
	}
}
