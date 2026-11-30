# Independent review of `go/types.Alias.Obj`

**Verdict: FAITHFUL**

Reviewed author commit `cbce4ca` against pinned Go 1.27.0. Returns the origin declaration object identity, including from a distinct instantiated alias. The native overlay checks the actual pointers and complete stored list order. Lean represents object and type identities as tokens. The scoped theorem and axiom audit passed.

Pinned Go and compiled Lean agree on all 1,287 fixtures in the finite registered domain on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations and distinguish nil metadata, immediate RHS versus terminal underlying type, declaration identity on instances, bound parameter indices and ordered arguments. General substitution, unresolved aliases and invalid binding remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/alias-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/alias-meta/review`.
Evidence SHA-256: `6ef15ee9feab8351e33a5fc04e52fdfb8544d6e05dd19f6a4b4da9a9159b3129`

## Independent review, 2026-11-28

The source reads the origin's object even for a distinct instance. The control rejects returning the instance object identity. The pinned native and Lean checks passed 1,287 bounded metadata cases with Go 1.27.0 on darwin/arm64. Six reviewer fixtures passed and eleven altered group outcomes were rejected.

The preceding digest was `544863e1493afb10f12adacc88c672c9be3b582db8fe8dbf48273cdf579dd15a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `376da661e45cc3b59c419e1ca574a8b2c71bbbaf33484e1a4b6e336569d53053`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86bde88601105fc06ecc9d4a7528949254c4e561bae3408b5362a1f52305ab2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceb5ac3c0895bc652e083ffaa4c24741c2a500b250e472215bc39fe0508ed397`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4411e2fad8514fb075f5b632300d93f1715660f9ecaa7e49a05abf1084c1a1ba`.
