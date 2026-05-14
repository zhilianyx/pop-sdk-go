package pop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

const (
	sdkVersion = "1.0.0"
	sdkType    = "GO"
)

// PopHttpClient is a thread-safe HTTP client for the PDD POP API.
// Reuse a single instance across goroutines — http.Client is safe for concurrent use.
type PopHttpClient struct {
	clientID     string
	clientSecret string
	httpClient   *http.Client
}

var _ PopClient = (*PopHttpClient)(nil)

// NewPopHttpClient creates a client. cfg may be nil (uses DefaultConfig).
func NewPopHttpClient(clientID, clientSecret string, cfg *HttpClientConfig) *PopHttpClient {
	if cfg == nil {
		cfg = DefaultConfig()
	}
	cfg.applyDefaults()

	transport := &http.Transport{
		MaxIdleConns:    cfg.MaxIdleConns,
		MaxConnsPerHost: cfg.MaxConnsPerHost,
	}
	if cfg.ProxyURL != "" {
		if u, err := url.Parse(cfg.ProxyURL); err == nil {
			transport.Proxy = http.ProxyURL(u)
		}
	}
	return &PopHttpClient{
		clientID:     clientID,
		clientSecret: clientSecret,
		httpClient: &http.Client{
			Timeout:   cfg.ResponseTimeout,
			Transport: transport,
		},
	}
}

func (c *PopHttpClient) SyncInvoke(req PopBaseRequest, accessToken *string, resp any) error {
	return c.SyncInvokeWithClientInfo(req, accessToken, &PopClientInfo{
		ClientID:     c.clientID,
		ClientSecret: c.clientSecret,
	}, resp)
}

func (c *PopHttpClient) SyncInvokeWithClientInfo(req PopBaseRequest, accessToken *string, info *PopClientInfo, resp any) error {
	params := buildParams(req, accessToken, info)
	params["sign"] = Sign(params, info.ClientSecret)

	var (
		httpReq *http.Request
		err     error
	)
	switch req.GetHttpMethod() {
	case GET:
		httpReq, err = buildGETRequest(GetAPIURL(req.GetPlatform()), params, req.GetHeaders())
	default:
		if fi := req.GetFileItem(); fi != nil {
			httpReq, err = buildMultipartRequest(GetAPIURL(req.GetPlatform()), params, fi, req.GetHeaders())
		} else {
			httpReq, err = buildJSONRequest(GetAPIURL(req.GetPlatform()), params, req.GetHeaders())
		}
	}
	if err != nil {
		return &ClientError{Code: ErrRequestBuild, Message: "build request failed", Cause: err}
	}

	httpReq.Header.Set("Pdd-Sdk-Version", sdkVersion)
	httpReq.Header.Set("Pdd-Sdk-Type", sdkType)

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return &ClientError{Code: ErrNetworkError, Message: "http request failed", Cause: err}
	}
	defer httpResp.Body.Close()

	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return &ClientError{Code: ErrNetworkError, Message: "read response body failed", Cause: err}
	}

        var base PopBaseResponse
        if json.Unmarshal(body, &base) == nil && base.ErrorResponse != nil {
                return &ClientError{Code: ClientErrorCode(base.ErrorResponse.ErrorCode), Message: base.ErrorResponse.ErrorMsg, Cause: fmt.Errorf("%s: %s", base.ErrorResponse.SubCode, base.ErrorResponse.SubMsg)}
        }

	if err := json.Unmarshal(body, resp); err != nil {
		return &ClientError{Code: ErrResponseDecode, Message: "decode response failed", Cause: err}
	}
	return nil
}

func (c *PopHttpClient) Destroy() error {
	c.httpClient.CloseIdleConnections()
	return nil
}

func buildParams(req PopBaseRequest, accessToken *string, info *PopClientInfo) map[string]string {
	params := map[string]string{
		"type":      req.GetType(),
		"client_id": info.ClientID,
		"timestamp": strconv.FormatInt(time.Now().Unix(), 10),
		"data_type": req.GetDataType(),
		"version":   req.GetVersion(),
	}
	for k, v := range req.GetUserParams() {
		params[k] = v
	}
	if accessToken != nil && *accessToken != "" {
		params["access_token"] = *accessToken
	}
	if id := req.GetTargetClientID(); id != "" {
		params["target_client_id"] = id
	}
	if id := req.GetPartnerID(); id != "" {
		params["partner_id"] = id
	}
	return params
}

func buildJSONRequest(apiURL string, params map[string]string, headers map[string]string) (*http.Request, error) {
	body, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req, nil
}

func buildGETRequest(apiURL string, params map[string]string, headers map[string]string) (*http.Request, error) {
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	req, err := http.NewRequest("GET", apiURL+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req, nil
}

func buildMultipartRequest(apiURL string, params map[string]string, fi *FileItem, headers map[string]string) (*http.Request, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range params {
		if err := w.WriteField(k, v); err != nil {
			return nil, fmt.Errorf("write field %s: %w", k, err)
		}
	}
	f, err := os.Open(fi.FilePath)
	if err != nil {
		return nil, fmt.Errorf("open file %s: %w", fi.FilePath, err)
	}
	defer f.Close()
	part, err := w.CreateFormFile("file", fi.FileName)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, f); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", apiURL, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req, nil
}
