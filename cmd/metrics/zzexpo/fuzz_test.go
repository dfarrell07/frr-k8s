package zzexpo

import (
	"bytes"
	"strings"
	"testing"

	"github.com/go-kit/log"
	"github.com/metallb/frr-k8s/cmd/metrics/collector"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
)

// Any vtysh output must yield valid exposition with no series outside frrk8s_*.
func FuzzExposition(f *testing.F) {
	f.Add(`{"default":{}}`, `{"10.0.0.1":{"remoteAs":65000,"bgpState":"Established","addressFamilyInfo":{"l2VpnEvpn":{"acceptedPrefixCounter":3,"sentPrefixCounter":4}}}}`, `{"10100":{"vni":10100,"type":"L2","tenantVrf":"v","vxlanIf":"x","numMacs":3,"numArpNd":2,"numRemoteVteps":1}}`, `[]`)
	f.Add(`{"default":{},"red":{}}`, `{"a\"}\nfake{x=\"1":{"bgpState":"Idle"}}`, `{"5":{"vni":5,"type":"L3","tenantVrf":"r\n","vxlanIf":"v\"x","numMacs":1,"numArpNd":1,"numRemoteVteps":"n/a"}}`, `[{"peer":"1.1.1.1","status":"up"}]`)
	f.Fuzz(func(t *testing.T, vrfs, neigh, vnis, bfd string) {
		cli := func(args string) (string, error) {
			switch {
			case strings.Contains(args, "vrf all json") && !strings.Contains(args, "neighbors"):
				return vrfs, nil
			case strings.Contains(args, "neighbors"):
				return neigh, nil
			case strings.Contains(args, "evpn vni"):
				return vnis, nil
			default:
				return bfd, nil
			}
		}
		reg := prometheus.NewPedanticRegistry()
		l := log.NewNopLogger()
		reg.MustRegister(collector.NewBGP(l, cli), collector.NewBFD(l, cli), collector.NewEVPN(l, cli))
		mfs, err := reg.Gather()
		if err != nil {
			t.Fatalf("gather: %v", err)
		}
		var buf bytes.Buffer
		enc := expfmt.NewEncoder(&buf, expfmt.NewFormat(expfmt.TypeTextPlain))
		for _, mf := range mfs {
			if !strings.HasPrefix(mf.GetName(), "frrk8s_") {
				t.Fatalf("unexpected family %q", mf.GetName())
			}
			if err := enc.Encode(mf); err != nil {
				t.Fatalf("encode: %v", err)
			}
		}
		p := expfmt.NewTextParser(model.LegacyValidation)
		back, err := p.TextToMetricFamilies(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatalf("exposition does not parse: %v\n%s", err, buf.String())
		}
		for name := range back {
			if !strings.HasPrefix(name, "frrk8s_") {
				t.Fatalf("injected family %q", name)
			}
		}
	})
}
