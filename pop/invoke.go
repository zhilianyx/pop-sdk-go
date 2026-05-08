package pop

// Invoke calls SyncInvoke and returns a typed pointer to the response.
// Example: resp, err := Invoke[PddOrderListGetResponse](client, req, &token)
func Invoke[T any](client PopClient, req PopBaseRequest, accessToken *string) (*T, error) {
	var resp T
	if err := client.SyncInvoke(req, accessToken, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Pointer helpers for creating *T from literals in request structs.
func StrPtr(s string) *string       { return &s }
func IntPtr(v int) *int             { return &v }
func Int64Ptr(v int64) *int64       { return &v }
func BoolPtr(v bool) *bool          { return &v }
func Float64Ptr(v float64) *float64 { return &v }
