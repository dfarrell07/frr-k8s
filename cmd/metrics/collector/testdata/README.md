# BFD captures

`bfd_scoped_{peers,counters}.json` are unmodified FRR 10.6.2 outputs captured on
2026-11-03 with `show bfd peers json` and `show bfd peers counters json`.
Image: `quay.io/frrouting/frr@sha256:89e5e1ec8b17c5dffaf57dbac58a29ebeb3731a84e5bc09dad1662adff2ba7f5`.
The real frr-k8s API conversion and templates generated two unnumbered neighbors
with a BFD profile, without raw configuration. Both BGP sessions established.
The peers use the same link-local address on separate links; the DUT uses
`fe80::a` on eth0 and `fe80::b` on eth1. Both BFD sessions were down in this
startup snapshot. The interface distinction is independent of session state.

`bfd_multihop_{peers,counters}.json` are FRR 10.4.3 numbered multihop captures,
ported unchanged from the [public prototype](https://github.com/dfarrell07/frr-k8s/tree/3261d65199b65979670df42f7cf526c10b278d66/cmd/metrics/collector/testdata).
FRR legitimately omits the interface in those replies. All addresses are lab data.
