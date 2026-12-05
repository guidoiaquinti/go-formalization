# Independent review of `reflect.cvtStringRunes`

**Verdict: FAITHFUL**

The pinned helper converts the string by ranging over its UTF-8 bytes and constructs a result of the requested rune-slice type. The Lean relation consumes each decoder decision, fixes the rune and its byte width, and preserves the exact result metadata. A separate theorem fixes the nonnil empty result. [Pinned conversion](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3668-L3670) · [Runtime conversion](https://github.com/golang/go/blob/go1.27.0/src/runtime/string.go#L237-L258) · [Lean model](../../../lean/GoLean/Reflect/CvtStringRunes.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 57,528 profiles. The corpus includes 6,528 deterministic cases and 17,000 inputs per PCG seed pair (17,0), (103,0), and (2027,0). Five independent controls exercise the empty string, a valid four-byte character followed by ASCII, three bytes encoding a surrogate, a truncated prefix, NUL, and U+10FFFF. The native control checks normalized read-only state, named rune slices, and distinct writable elements across two conversions. The kernel rejects advancing one extra byte and returning a nil empty slice. The Lean claim projects backing allocation to nilness, and its content proof depends on the existing UTF-8 decoder. [Comparison](../../../difftest/reflect/cvt-string-runes/check.go) · [Reviewer control](../../../difftest/reflect/cvt-string-runes/review/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=cvtStringRunes
```

Evidence SHA-256: `5b692989f5399913de9488afabf2df2cb10d1f7a77aa5692ed72bc6242f70ced`
