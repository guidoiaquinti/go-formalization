# Independent review of `net/url.parse`

**Verdict: FAITHFUL**

Evidence SHA-256: `d5d538818656a350193b313d368d4c91e9b512ba9129d3f177dbbac20e081f95`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `e4e44c027673bf5748fa75a2f51eb61e57714a920153acdaf656f36f5083a198`.

Pinned Go rejects control bytes before inspecting request-mode emptiness or the asterisk shortcut. The model then applies the scheme and query split, distinguishes opaque, reference and request paths, and delegates authority and path decoding. I checked the first path segment restriction, the triple-slash reference exception, and the separate rules for scheme-relative authority and OmitHost. A lone trailing question mark sets ForceQuery. Multiple question marks leave the remaining query bytes intact.

The same-package check directly calls the core in both modes, compares all fields with a component oracle, and confirms the nil result and typed error on failure. Lean proves the control byte, empty request and asterisk branches. The replay passed 1,458 boundaries and 60,000 samples on darwin/arm64 with Go 1.27.0 using seeds 17, 2718 and 65537.

All 16 shared reviewer fixtures passed. Bypassing control byte rejection failed one core fixture. Treating requests as references failed all three core request fixtures, which observe empty, relative and double-slash inputs.

```sh
make verify TARGET=net/url
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/net/url/parse-url/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
