//go:build js

package core

import (
	"context"
	"net"
	"net/url"

	"github.com/coder/websocket"
)

// The browser performs TLS itself for wss://, so the node TLS configuration
// (self-signed certificate, SNI override) cannot be applied here.
func (l *linkWSS) dial(ctx context.Context, url *url.URL, _ linkInfo, _ linkOptions) (net.Conn, error) {
	wsconn, _, err := websocket.Dial(ctx, url.String(), &websocket.DialOptions{
		Subprotocols: []string{"ygg-ws"},
	})
	if err != nil {
		return nil, err
	}
	return &linkWSSConn{
		Conn: websocket.NetConn(ctx, wsconn, websocket.MessageBinary),
	}, nil
}
