// Command serve runs the plugin as a process of its own, on the descriptors core hands it.
package main

import (
	device "github.com/opencharly/plugin-device"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(device.NewServer()) }
