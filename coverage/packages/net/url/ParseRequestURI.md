# Independent review of `net/url.ParseRequestURI`

**Verdict: FAITHFUL**

Evidence SHA-256: `d2620493bd3b7a1c814dc3825715c2bf2d15d56036c078aa83dd253c81e22c16`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `a353af905c1cd48dab23ecbf890c8c6e8145272e2e937a10ac053d23e8ab8388`.

Pinned Go passes the complete input into the core parser with request mode enabled. It wraps failures with that same input. The Lean wrapper models this directly and proves both empty-request rejection and the raw-hash path case. The Go differential observes the exact URL fields and typed parse error, including the absence of a fragment split.

The replay passed 1,458 boundaries and 60,000 samples on darwin/arm64 with Go 1.27.0 using seeds 17, 2718 and 65537, and all 16 shared reviewer fixtures passed. Cutting the request at the hash failed two fixtures. It changed the successful path in one case and changed both the wrapped input and the invalid escape payload in the other.

```sh
make verify TARGET=net/url
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/net/url/parse-url/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
