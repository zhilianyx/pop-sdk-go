package pop

type PopBaseResponse struct {
	ErrorResponse *ErrorResponse `json:"error_response,omitempty"`
	RequestID     string         `json:"request_id,omitempty"`
}

type ErrorResponse struct {
	RequestID string `json:"request_id,omitempty"`
	ErrorCode int    `json:"error_code,omitempty"`
	ErrorMsg  string `json:"error_msg,omitempty"`
	SubCode   string `json:"sub_code,omitempty"`
	SubMsg    string `json:"sub_msg,omitempty"`
}
