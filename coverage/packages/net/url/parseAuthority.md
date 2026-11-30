# Independent review of `net/url.parseAuthority`

**Verdict: FAITHFUL**

Evidence SHA-256: `ef79d16e7102cee9cc56efc67821a95a8a802195437ff4bb95ff57215224890c`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `044a73381c0aa7a782a983d7034382f82a76cecc2b2d6b19dc769d3de6bcc449`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `f1cbbd79d9ae491ac7f3478a59dc5b02d82e1f366ff9431e684296bb78bee253`.

Pinned Go splits the authority at the last at sign and calls the host parser before validating credentials. For valid user information the first colon separates username and password, and each is unescaped in that order. The presence of a literal colon determines whether the password is set even when its decoded value is empty. Lean follows that order and delegates host parsing and user-password decoding to the existing models.

The same-package differential calls Go directly and compares exact host and credential bytes, nilness, password presence and the error outcome. Its separate specification splits components and delegates host parsing to pinned Go. The Lean theorems cover the general no-user case and examples for host error precedence, an empty password and a password containing a literal colon. The replay passed 2,550 boundaries and 60,000 sampled cases on darwin/arm64 using seeds 17, 2718 and 65537.

Pinned Go passed ten additional fixtures. Splitting at the first at sign, splitting at the last colon, treating an empty password as absent and validating user information before the host each failed one fixture. The reviewer fixtures also distinguish a typed username escape error from the later typed password escape error.

```sh
make verify TARGET=net/url
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/net/url/parse-authority/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
