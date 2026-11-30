# Independent review of `net/url.URL.ResolveReference`

**Verdict: FAITHFUL**

Evidence SHA-256: `ef6f0db83ef65c3ff2ddf53624a2620565ea5faa77257604cad2fca7b3efa865`

Go starts with a shallow copy of the reference. It reads the base scheme only if the reference has no scheme. An absolute or authority-bearing reference takes the path normalization branch. Other paths select between opaque resolution and inheritance of the base’s scheme, authority, query, or fragment. I checked that the opaque branches clear the decoded path without clearing the copied raw-path hint. Lean models the field decisions and delegates path resolution and path updating.

The Go fixture compares every resulting field, checks that neither input changes, and verifies both distinct URL identity and reused credential identity. Nil-access behavior is checked as a runtime panic. Pinned Go and Lean agreed on 4,896 boundary cases and 60,000 sampled cases using seeds 17, 2718 and 65537 on darwin/arm64. All 11 shared reviewer fixtures passed. Skipping query and fragment inheritance failed two fixtures. Reading the base scheme too early and reusing the base URL each failed one.

```sh
make verify TARGET=net/url
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/net/url/resolve-reference/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
