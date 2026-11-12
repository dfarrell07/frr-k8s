# FRR metrics

Existing BGP/BFD series, authentication and HTTPS behavior are preserved. The
same collectors run in Kubernetes and on external hosts.

| New series | Labels | Meaning |
| --- | --- | --- |
| `frrk8s_bgp_family_announced_prefixes`, `frrk8s_bgp_family_received_prefixes` | `peer,vrf,afi,safi` | FRR's per-family advertised/accepted prefix counts |
| `frrk8s_evpn_vni_info` | `vni,vrf,type,interface` | Observed L2/L3 VNI inventory, value 1 |
| `frrk8s_evpn_macs`, `frrk8s_evpn_neighbors`, `frrk8s_evpn_remote_vteps` | `vni,vrf` | L2 MAC, ARP/ND and known remote-VTEP counts |
| `frrk8s_scrape_success` | `collector` (`bgp`, `bfd`, `evpn`) | 1 if all of the collector's reads and parses succeeded, 0 otherwise |

Family gauges distinguish `ipv4/unicast`, `ipv6/unicast` and `l2vpn/evpn`.
Missing counts are omitted; explicit zeros are exported. Existing prefix totals
still sum all families, including those without a new family gauge.
Message counters remain per BGP session.

Each collector reports scrape success independently, including failures after partial
observations such as BFD sessions. Empty inventories succeed; missing optional counts
remain absent. `min without (collector) (frrk8s_scrape_success)` gives aggregate health
only together with checks that every expected collector series is present. Read/parse
success does not establish expected-object coverage; also check target `up` and registry errors.

The VNI collector adds one `show evpn vni json` read per scrape. A failed read/parse
omits VNI measurements; L3 VNIs have inventory only.
Inventory and known VTEPs do not establish forwarding health. MAC/ARP-ND counts
measure occupancy, not learning-event rates.

Parser tests are based on a [FRR 10.4.3 capture](https://github.com/dfarrell07/frr-k8s/blob/87f63e17f5d234c03f1b9ddd721f0960b50d1f37/cmd/metrics/collector/testdata/evpn_vni.json).
Existing generated-configuration EVPN tests exercise the authenticated endpoint.
