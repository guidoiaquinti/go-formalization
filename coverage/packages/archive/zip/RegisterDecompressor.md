# Independent review of `archive/zip.RegisterDecompressor`

**Verdict: FAITHFUL**

Evidence SHA-256: `6694ce9ff2edb19b7e529cc69b4ef8a436933d70d801746efef0a05cc37e66bf`

The source passes the supplied method and decompressor to LoadOrStore. An absent key acquires the supplied callback. Any existing key, including a typed nil callback, causes the pinned `decompressor already registered` panic and retains its value. The Lean outer option represents map membership independently of the inner callback option. The three theorems cover insertion, rejecting duplicates without changing the table, and preserving arbitrary peer keys. The claim covers sequential observations, with concurrent execution and registry internals outside scope. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/archive/zip/register.go#L119-L123)

Go 1.27.0 darwin/arm64 and Lean agreed on 393,208 transitions, covering all 65,536 method IDs. The direct overlay exercised both nil and tagged replacements across absent, nil and tagged initial bindings on nonbuiltins, plus real duplicate registrations at Store and Deflate. It checked whether the installed callback was typed nil or recovered the expected tag and verified that builtin identities survived.

The independent control registers a callback at peer method 64992 and typed nil at method 64991. Pinned Go panics when asked to replace 64991, leaving the typed nil and peer unchanged. The mutant treats stored nil as missing and installs the replacement without panicking.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/register-codecs/check.go
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/register-codecs/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
