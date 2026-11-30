# Independent review of `net/url.parseHost`

**Verdict: FAITHFUL**

Evidence SHA-256: `9ae926e974589c769f8fdc76cef2bc0e03714990a20dca5f28905f25819b3f7a`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `68c77327f526ac61285c12ab2727024bf68bf1513d492584742e4c5e9224bd5c`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `6be4d4198188a984acb2a556f23a94311bfebba9843a979dafb18366717502d0`.

I checked the last-opening-bracket dispatch, last closing bracket, optional port validation, and the split at the first encoded zone delimiter in Go 1.27.0. The model uses separate host and zone decoding modes, then delegates IPv6 validation and error rendering to the existing netip models. It accepts IPv4-mapped IPv6 addresses and rejects a plain bracketed IPv4 address. For unbracketed hosts, the initial colon gives the suffix to validate for strict HTTP and HTTPS. Other branches validate from the last colon. The model treats the setting as enabled or disabled and excludes compatibility metric increments.

Lean proves representative missing-bracket, strict-colon, permissive-colon and zone cases. The same-package Go test calls the pinned declaration directly with both setting values and compares the result against an independent component-based specification using pinned unescape and address primitives. It checks exact output bytes, typed escape errors and address-error wrapping. The replay passed 320 boundaries and 60,000 sampled cases on darwin/arm64 using seeds 17, 2718 and 65537.

Pinned Go passed all ten reviewer fixtures. Always using the permissive setting, leaving the zone delimiter escaped, and accepting bracketed IPv4 each failed one fixture. The setting cases hold the host bytes fixed and distinguish HTTP rejection from permissive HTTPS and PostgreSQL results.

```sh
make verify TARGET=net/url
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/net/url/parse-host/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
