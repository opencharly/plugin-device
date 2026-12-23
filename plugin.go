// Package device serves the capability type `device`: a hardware interface of the host, such as `kvm`.
//
// cmd/serve starts the server as a process of its own. A charly binary that carries the plugin calls NewServer in
// its own process (D-CORE-4, D-PROTO-3).
package device

import (
	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// NewServer is the plugin's method-table server. The driver of the deployment grants the device itself (D-CAP-2).
func NewServer() pb.CharlyServer {
	return sdk.NewTypeServer("github.com/opencharly/plugin-device", "device", nil)
}
