# Independent review of `net/url.Parse`

**Verdict: FAITHFUL**

Evidence SHA-256: `7e1e8a07af07771fff8a7d98f4c3552e1ad87e236d0400dc23c642b1ae945934`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `36792c1ac5171125a45a7758ea4f3a61f179fa17ef753270b09e93baa0a93825`.

Pinned Go cuts the first fragment delimiter before calling the core parser in reference mode. A core error wraps the prefix. A later fragment error wraps the original input. Lean preserves the corresponding input and delegates the fragment’s decoded bytes and raw hint to the existing escaping logic. The Go harness checks the wrapper’s operation and input, the typed error payload, and every parsed field.

The replay passed 1,458 boundaries and 60,000 samples on darwin/arm64 with Go 1.27.0 using seeds 17, 2718 and 65537, and all 16 shared reviewer fixtures passed. Using the full input for a core error failed the missing-scheme fixture. The fragment fixture confirms that a second hash remains part of the fragment and the malformed fragment fixture requires the original input in the wrapper.

```sh
make verify TARGET=net/url
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/net/url/parse-url/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
