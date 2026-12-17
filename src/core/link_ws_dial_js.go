//go:build js

package core

import (
	"context"
	"net"
	"net/url"

	"github.com/coder/websocket"
)

// Browsers have no raw sockets: coder/websocket dials through the JavaScript
// WebSocket API, so DNS and TLS are the browser's job and the HTTPClient and
// Host options of the generic dialer do not exist on this platform.
func (l *linkWS) dial(ctx context.Context, url *url.URL, _ linkInfo, _ linkOptions) (net.Conn, error) {
	wsconn, _, err := websocket.Dial(ctx, url.String(), &websocket.DialOptions{
		Subprotocols: []string{"ygg-ws"},
	})
	if err != nil {
		return nil, err
	}
	return &linkWSConn{
		Conn: websocket.NetConn(ctx, wsconn, websocket.MessageBinary),
	}, nil
}
