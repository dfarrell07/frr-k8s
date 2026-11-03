// SPDX-License-Identifier:Apache-2.0

package collector

import (
	"errors"
	"os"
	"testing"

	"github.com/go-kit/log"
	"github.com/prometheus/client_golang/prometheus"
)

func capturedBFD(t *testing.T, fixture string) *bfd {
	t.Helper()
	peers, err := os.ReadFile("testdata/" + fixture + "_peers.json")
	if err != nil {
		t.Fatal(err)
	}
	counters, err := os.ReadFile("testdata/" + fixture + "_counters.json")
	if err != nil {
		t.Fatal(err)
	}
	c := mockNewBFD(log.NewNopLogger())
	c.frrCli = func(command string) (string, error) {
		switch command {
		case "show bgp vrf all json":
			return `{"default":{}}`, nil
		case "show bfd vrf default peers json":
			return string(peers), nil
		case "show bfd vrf default peers counters json":
			return string(counters), nil
		default:
			t.Fatalf("unexpected command %q", command)
			return "", nil
		}
	}
	return c
}

func TestBFDInterfaceIdentity(t *testing.T) {
	for _, tc := range []struct {
		name       string
		fixture    string
		peer       string
		interfaces []string
	}{
		{"scoped link-local peers", "bfd_scoped", "fe80::1", []string{"eth0", "eth1"}},
		{"numbered peer without interface", "bfd_multihop", "10.80.0.3", []string{""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := prometheus.NewRegistry()
			r.MustRegister(capturedBFD(t, tc.fixture))
			families, err := r.Gather()
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]bool{
				"frrk8s_bfd_session_up":            true,
				"frrk8s_bfd_control_packet_input":  true,
				"frrk8s_bfd_control_packet_output": true,
				"frrk8s_bfd_echo_packet_input":     true,
				"frrk8s_bfd_echo_packet_output":    true,
				"frrk8s_bfd_session_up_events":     true,
				"frrk8s_bfd_session_down_events":   true,
				"frrk8s_bfd_zebra_notifications":   true,
			}
			for _, family := range families {
				if !want[family.GetName()] {
					t.Fatalf("unexpected family %s", family.GetName())
				}
				delete(want, family.GetName())
				if len(family.Metric) != len(tc.interfaces) {
					t.Fatalf("%s: got %d sessions, want %d", family.GetName(), len(family.Metric), len(tc.interfaces))
				}
				seen := map[string]bool{}
				for _, metric := range family.Metric {
					labels := map[string]string{}
					for _, label := range metric.Label {
						labels[label.GetName()] = label.GetValue()
					}
					if len(labels) != 3 || labels["peer"] != tc.peer || labels["vrf"] != "default" {
						t.Fatalf("%s: unexpected labels %v", family.GetName(), labels)
					}
					seen[labels["interface"]] = true
				}
				for _, iface := range tc.interfaces {
					if !seen[iface] {
						t.Fatalf("%s: missing interface %q", family.GetName(), iface)
					}
				}
			}
			if len(want) != 0 {
				t.Fatalf("missing families: %v", want)
			}
		})
	}
}

func TestBFDInterfaceReadFailures(t *testing.T) {
	for _, tc := range []struct {
		name     string
		command  string
		output   string
		err      error
		families int
	}{
		{"peer failure", "show bfd vrf default peers json", "", errors.New("query failed"), 0},
		{"counter failure", "show bfd vrf default peers counters json", "", errors.New("query failed"), 1},
		{"invalid counters", "show bfd vrf default peers counters json", "{", nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := capturedBFD(t, "bfd_scoped")
			cli := c.frrCli
			c.frrCli = func(command string) (string, error) {
				if command == tc.command {
					return tc.output, tc.err
				}
				return cli(command)
			}
			r := prometheus.NewRegistry()
			r.MustRegister(c)
			families, err := r.Gather()
			if err != nil || len(families) != tc.families {
				t.Fatalf("got %d families and error %v; want %d", len(families), err, tc.families)
			}
			// Preserve existing partial-collection behavior: a failed counter
			// read leaves the already collected session states available.
			if len(families) != 0 && (families[0].GetName() != "frrk8s_bfd_session_up" || len(families[0].Metric) != 2) {
				t.Fatalf("unexpected session-state result: %v", families)
			}
		})
	}
}
