# Independent review of `net/url.URL.joinPath`

**Verdict: FAITHFUL**

Evidence SHA-256: `69273a66ade7e9fa50cb6f934bee8c057e269106da738f0e2055059b0c012787`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `90fbe81ab7a4cc189214f155ff8436b9f9cc1cd1c65a907bf928033e003a9a6d`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `71d8a34ff10c0d080dd265b5715fb956dee58620fe164460cc1261d8e7faa184`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `be6ed903b32db5ef071798e2e8dbf44a966cc81bf32c4c54ec7663e1d25528c1`.

I checked the shared suffix array and filepath changes. This method model and its check and control match the prior reviewed versions. The differential replay passed 130 boundaries and 60,000 samples with seeds 17, 2718 and 65537, and the seven reviewer fixtures passed.

Previous fingerprint `2e717c3cb5e596b08e1968bcffdc34afde7d045ca29d7fcd67d586440907c6dc`

I checked the shared ZIP, URL and filepath changes. This method model and its check and control match the prior reviewed versions. The differential replay passed 130 boundaries and 60,000 samples with seeds 17, 2718 and 65537, and the seven reviewer fixtures passed.

Previous fingerprint `95dfe7fc17cf80fc4bee214e179bbfde03e5e006798db2ace3eb99c760c5bee5`

I checked the added package-level wrapper and the shared-source changes. This method model and its check and control match the prior reviewed versions. The differential replay passed 130 boundaries and 60,000 samples with seeds 17, 2718 and 65537, and the seven reviewer fixtures passed.

Previous fingerprint `60a4dc0b8a89d0a83169391ff1e18100b93c28bad4ce043d425232c5ba5bae42`

Pinned Go starts with `EscapedPath`, prefixes a synthetic slash for a relative path, and removes that slash after cleaning. This clamps excess parents at the synthetic root. The empty base with no supplied elements returns a slash through the trailing-separator rule. Both Lean and Go use the final supplied element to decide whether to restore a trailing slash. Without added elements the possibly prefixed base fills that role. The model delegates to the existing Unix path join, escaped-path selection, and path-update models. The Go overlay checks a distinct returned receiver, unchanged original and input elements, copied URL fields, exact path fields, and the private method's escape error.

The two Lean examples cover slash restoration and a malformed percent escape with a retained path state. Pinned Go and the compiled Lean model agreed on 130 boundary fixtures and 60,000 sampled fixtures on darwin/arm64 using seeds 17, 2718 and 65537. Both Go methods passed seven independent fixtures. Omitting the synthetic root failed two, including joining base `a` with `../../b`. Omitting slash restoration failed two. Suppressing the private error and returning nil on the public error path each failed the malformed escape fixture.

```sh
make verify TARGET=net/url
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/net/url/join-path/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
