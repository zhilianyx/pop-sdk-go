# pop-sdk-go

Go SDK for the Pinduoduo (PDD) Open Platform (POP) API — a Go port of the official Java pop-sdk v1.24.42.

## Installation

```bash
go get github.com/gavin5210/pop-sdk-go
```

## Quick Start

Make API calls using the generic `pop.Invoke` helper, which returns a typed response struct.

```go
package main

import (
    "fmt"
    "log"

    "github.com/gavin5210/pop-sdk-go/api/pop/request"
    "github.com/gavin5210/pop-sdk-go/api/pop/response"
    "github.com/gavin5210/pop-sdk-go/pop"
)

func main() {
    client := pop.NewPopHttpClient("YOUR_CLIENT_ID", "YOUR_CLIENT_SECRET", nil)
    defer client.Destroy()

    accessToken := "YOUR_ACCESS_TOKEN"

    req := &request.PddOrderListGetRequest{
        OrderStatus: pop.IntPtr(1),
    }

    resp, err := pop.Invoke[response.PddOrderListGetResponse](client, req, &accessToken)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Orders: %+v\n", resp)
}
```

## OAuth Token

Use `PopAccessTokenClient` to exchange an authorization code for an access token or to refresh an existing token.

```go
package main

import (
    "fmt"
    "log"

    "github.com/gavin5210/pop-sdk-go/pop"
)

func main() {
    tokenClient := pop.NewPopAccessTokenClient("YOUR_CLIENT_ID", "YOUR_CLIENT_SECRET")
    defer tokenClient.Destroy()

    // Generate: exchange authorization code for access token
    token, err := tokenClient.Generate("AUTH_CODE")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Access token: %s\n", token.AccessToken)
    fmt.Printf("Refresh token: %s\n", token.RefreshToken)
    fmt.Printf("Expires at: %d\n", token.ExpiresAt)

    // Refresh: exchange refresh token for a new access token
    refreshed, err := tokenClient.Refresh(token.RefreshToken)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("New access token: %s\n", refreshed.AccessToken)
}
```

## WebSocket Messages

Implement `message.MessageHandler` and connect with `WsClient` to receive real-time push messages from PDD.

```go
package main

import (
    "fmt"
    "log"

    "github.com/gavin5210/pop-sdk-go/message"
)

// OrderHandler implements message.MessageHandler.
type OrderHandler struct{}

func (h *OrderHandler) OnMessage(msg *message.Message) error {
    fmt.Printf("Received message type=%s mallID=%d content=%s\n",
        msg.Type, msg.MallID, msg.Content)
    // Return a non-nil error to send a Fail ACK to the server.
    return nil
}

func main() {
    handler := &OrderHandler{}
    wsClient := message.NewWsClient("YOUR_CLIENT_ID", "YOUR_CLIENT_SECRET", handler)

    if err := wsClient.Connect(); err != nil {
        log.Fatal(err)
    }
    defer wsClient.Close()

    fmt.Println("WebSocket connected:", wsClient.IsOnline())

    // Block until your application exits.
    select {}
}
```

## Domain Switching

The SDK targets `gw-api.pinduoduo.com` by default. Use the functions below to switch to the backup domain (`gw-api.yangkeduo.com`) when needed.

```go
import "github.com/gavin5210/pop-sdk-go/pop"

// Manually enable or disable the backup domain.
pop.EnableBackupDomain()
pop.DisableBackupDomain()

// Start a background probe that automatically switches domains
// when the primary failure rate exceeds 60% over 5 consecutive checks.
pop.StartAutoDomainSwitch()

// Stop the background probe.
pop.StopAutoDomainSwitch()
```

## License

MIT
