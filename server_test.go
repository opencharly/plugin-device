package device

import (
	"reflect"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestABindingHoldsTheNameAlone(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	for _, need := range []spec.BindNeed{
		{Type: "device", Name: "kvm", Config: spec.Opaque{}},
		{Type: "device", Name: "vhost_net", Config: spec.Opaque{"exclusive": true}},
	} {
		got, failed := plugintest.Bind(t.Context(), t, plugin, spec.BindInput{Need: need, Provided_by: "web", Deployment: "web"})
		if want := (spec.Opaque{"device": map[string]any{}, "name": string(need.Name)}); failed != "" || !reflect.DeepEqual(got, want) {
			t.Errorf("with %v: bound %v, error %q, want %v", need.Config, got, failed, want)
		}
	}
}
