# Independent review of `net/url.URL.JoinPath`

**Verdict: FAITHFUL**

Evidence SHA-256: `5283c6344a80df5383b107ec7f35bd87f219e05d324e45b46f9fa9cc81055cc3`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `212f92318fddff7c2a08d33eb39674639ca9260ecc305b7283d262925c3c649b`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `57791d2dbf3d41ee1e9ee654ee2c1dee11ae50b8193e475b71326e9e3d7400e8`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `18e7d3f646247aab0b5cc557b69450fac0a3c3a2f65b859eaf72b48b7aa7f851`.

I checked the shared suffix array and filepath changes. This method model and its check and control match the prior reviewed versions. The differential replay passed 130 boundaries and 60,000 samples with seeds 17, 2718 and 65537, and the seven reviewer fixtures passed.

Previous fingerprint `9426acb1ab3d7fb467def10c2542810b028be15aaa4c169e1fb47226ac77cd37`

I checked the shared ZIP, URL and filepath changes. This method model and its check and control match the prior reviewed versions. The differential replay passed 130 boundaries and 60,000 samples with seeds 17, 2718 and 65537, and the seven reviewer fixtures passed.

Previous fingerprint `1b93cbc452bdd60760aeeee047a8440c60a97b592ef886b039e2390531d6bbe3`

I checked the added package-level wrapper and the shared-source changes. This method model and its check and control match the prior reviewed versions. The differential replay passed 130 boundaries and 60,000 samples with seeds 17, 2718 and 65537, and the seven reviewer fixtures passed.

Previous fingerprint `669ec61b4e019434e2d97cee24b349438e8313c23097da4695d095219b23de7e`

Pinned Go starts with `EscapedPath`, prefixes a synthetic slash for a relative path, and removes that slash after cleaning. This clamps excess parents at the synthetic root. The empty base with no supplied elements returns a slash through the trailing-separator rule. Both Lean and Go use the final supplied element to decide whether to restore a trailing slash. Without added elements the possibly prefixed base fills that role. The model delegates to the existing Unix path join, escaped-path selection, and path-update models. The Go overlay checks a distinct returned receiver, unchanged original and input elements, copied URL fields, exact path fields, and error suppression in the public wrapper.

The two Lean examples cover slash restoration and a malformed percent escape with a retained path state. Pinned Go and the compiled Lean model agreed on 130 boundary fixtures and 60,000 sampled fixtures on darwin/arm64 using seeds 17, 2718 and 65537. Both Go methods passed seven independent fixtures. Omitting the synthetic root failed two, including joining base `a` with `../../b`. Omitting slash restoration failed two. Suppressing the private error and returning nil on the public error path each failed the malformed escape fixture.

```sh
make verify TARGET=net/url
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/net/url/join-path/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
