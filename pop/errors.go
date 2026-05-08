package pop

type ClientErrorCode int

const (
	ErrNetworkError   ClientErrorCode = 10001
	ErrResponseDecode ClientErrorCode = 10002
	ErrRequestBuild   ClientErrorCode = 10003
	ErrServerError    ClientErrorCode = 10004
)

type ClientError struct {
	Code    ClientErrorCode
	Message string
	Cause   error
}

func (e *ClientError) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *ClientError) Unwrap() error { return e.Cause }
