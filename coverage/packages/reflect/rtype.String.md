# Independent review of `reflect.rtype.String`

**Verdict: FAITHFUL**

The pinned method resolves the encoded name and reads the ExtraStar flag. The Lean equations establish that the exact resolved bytes survive when the flag is clear and that a valid marked name loses only its first byte. The Go comparison reads the flag and raw name from genuine descriptors and tests the displayed string against independent spellings. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L601-L607) · [Lean model](../../../lean/GoLean/Reflect/TypeString.lean)

The differential check passed all 32 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Four reviewer cases cover a Unicode name, one and two pointer stars, and a dynamic struct with an interior star in a tag. Never removing the first byte disagreed on one case and broke the marked theorem. Always removing it disagreed on three and broke the unmarked theorem. [Comparison](../../../difftest/reflect/type-string/check.go) · [Reviewer control](../../../difftest/reflect/type-string/review/main.go)

Name-offset resolution and construction, malformed descriptors, and backing string identity are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.String
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-string/review
```

Evidence SHA-256: `70626fb8fe3d72babc8b3086734de213f27708c45f27c1e2e33b827c9f0988e5`
