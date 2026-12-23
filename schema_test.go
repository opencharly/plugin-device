package device

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestADeviceIsOneOfTheHostsAndCarriesNothing(t *testing.T) {
	words := map[string]bool{`"/dev/kvm"`: false, `"vhost-net"`: false, `"gpu"`: false}
	for _, word := range []string{"kvm", "render", "fuse", "tun", "vhost_net", "vsock", "hwrng", "kfd"} {
		words[`"`+word+`"`] = true
	}
	plugintest.Schema(t, map[string]map[string]bool{
		"#DeviceType.key":   words,
		"#DeviceType.need":  {`{}`: true, `{"path":"/dev/kvm"}`: false},
		"#DeviceType.use":   {`{}`: true, `{"default":"kvm"}`: false},
		"#DeviceType.lease": {`true`: true, `false`: false},
	})
}
