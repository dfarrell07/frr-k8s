package zznb

import (
	"encoding/json"
	"testing"

	"github.com/metallb/frr-k8s/internal/frr"
)

var seeds = []string{
	`{"10.0.0.1":{"remoteAs":65000,"localAs":65001,"bgpState":"Established","bgpTimerUpEstablishedEpoch":1,"addressFamilyInfo":{"l2VpnEvpn":{"acceptedPrefixCounter":3,"sentPrefixCounter":4},"ipv4Unicast":{"acceptedPrefixCounter":1,"sentPrefixCounter":2},"ipv6Unicast":{"acceptedPrefixCounter":0}},"messageStats":{"opensSent":2,"opensRecv":2,"notificationsSent":0,"updatesSent":5,"updatesRecv":7,"keepalivesSent":9,"keepalivesRecv":9,"routeRefreshSent":0,"capabilitySent":0,"totalSent":20,"totalRecv":20}}}`,
	`{"fe80::1%eth0":{"remoteAs":65000,"bgpState":"Active","addressFamilyInfo":{}},"eth1":{"remoteAs":65002,"bgpState":"Idle"}}`,
	`{"10.0.0.1":{"bgpState":"Established","addressFamilyInfo":{"l2VpnEvpn":{"acceptedPrefixCounter":null}}}}`,
	`{}`, `null`, `[]`,
}

func FuzzNeighbours(f *testing.F) {
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		ns, err := frr.ParseNeighbours(s)
		if err != nil {
			return
		}
		for _, n := range ns {
			if n == nil {
				t.Fatal("nil neighbor without error")
			}
			if _, e := json.Marshal(n); e != nil {
				t.Fatalf("neighbor not marshalable: %v", e)
			}
		}
	})
}

func FuzzNeighbour(f *testing.F) {
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n, err := frr.ParseNeighbour(s)
		if err == nil && n == nil {
			t.Fatal("nil neighbor without error")
		}
	})
}
