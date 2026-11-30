# Independent review of `net/url.JoinPath`

**Verdict: FAITHFUL**

Evidence SHA-256: `07a015cec5e2e935013b988b45303dfcac0e336832e45657bf5c122c4a84de74`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `f79d2a4a8971415a38509422aa09aad9145af31978ba1621333bf7a2f6570873`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `fc6b00cce9386b5f158f369549b7d7853fc12bdae90f8a93bcdc09f6fc621b80`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `8e5372204bdd3ebdf0f0a8c7eec6877ba76fb5e4ea9cd84487264b6db0e1cf1f`.

I checked the shared suffix array and filepath changes. The package-level JoinPath model, dependencies, differential check and control match the reviewed sources. The replay passed 216 boundaries, 60,000 samples using seeds 17, 2718 and 65537, and all eight reviewer fixtures.

Previous fingerprint `0e640f44a5d454679949c152088a6a44154cc0d7ac672152e092c4f86debf204`

I checked the shared ZIP, URL and filepath changes. The package-level JoinPath model, dependencies, differential check and control match the reviewed sources. The replay passed 216 boundaries, 60,000 samples using seeds 17, 2718 and 65537, and all eight reviewer fixtures.

Previous fingerprint `c1ebcd12ba3a19f1361deedc0dba90acf5a200b619846168ce6cd5d670337b00`

Pinned Go checks the result of parsing the base before it calls the private path join. It returns either error with an empty string and calls `URL.String` only after both operations succeed. Lean uses the delegated parse outcome, joins the path using the existing private helper model, and passes the updated URL to the serializer. The three theorems establish these branches for arbitrary supplied outcomes satisfying their hypotheses. Parsing and allocation are outside the modeled claim.

The direct Go differential check uses a separate Parse call to obtain the input fields or typed parse error and uses PathUnescape to distinguish the join error. Successful output is compared with the URL method followed by URL.String. The compiled Lean model and pinned Go agreed byte for byte on 216 boundary pairs and 60,000 sampled pairs on darwin/arm64 using seeds 17, 2718 and 65537. The Go check also requires an empty output for both error branches.

All eight reviewer fixtures passed. Using the public URL method that suppresses join errors failed the malformed element case. Suppressing parse errors failed two cases, including one with both malformed base and elements. Returning only the escaped path failed the authority/query/fragment case and the opaque URL case.

```sh
make verify TARGET=net/url
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/net/url/package-join-path/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
