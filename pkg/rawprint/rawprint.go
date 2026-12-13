// Package rawprint sends raw printer data over TCP (port 9100).
package rawprint

import (
	"context"

	"github.com/sasaron/labelraster/internal/rawprint"
)

// DefaultPort is the raw printing port.
const DefaultPort = rawprint.DefaultPort

// Send dials addr, writes data and closes the connection. Port 9100 is used when addr has none.
func Send(ctx context.Context, addr string, data []byte) error {
	return rawprint.Send(ctx, addr, data)
}
