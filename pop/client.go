// pop/client.go (minimal stub — full definition in Task 7)
package pop

type PopClient interface {
	SyncInvoke(req PopBaseRequest, accessToken *string, resp any) error
	SyncInvokeWithClientInfo(req PopBaseRequest, accessToken *string, clientInfo *PopClientInfo, resp any) error
	Destroy() error
}
