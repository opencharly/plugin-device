// Package device serves the capability type `device`: a hardware interface of the host, such as `kvm`.
//
// Core calls NewServer in its own process for the copy its binary carries, and cmd/serve starts the
// same server as a process of its own (D-CORE-4, D-PROTO-3).
package device

import (
	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// NewServer is the plugin's method-table server. The driver of the deployment grants a device (DESIGN §8.1),
// so a binding carries nothing beyond its name.
func NewServer() pb.CharlyServer {
	return sdk.NewTypeServer("github.com/opencharly/plugin-device", "device", nil)
}
