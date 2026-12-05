# Independent review of `reflect.cvtBytesString`

**Verdict: FAITHFUL**

The pinned helper reads the byte slice, converts it to a string, and constructs a result of the requested type with normalized read-only flags and no addressability. One theorem fixes byte content and metadata for every present slice, including empty slices. The other equates nil and empty slice results. [Pinned conversion](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3653-L3655) · [Lean model](../../../lean/GoLean/Reflect/CvtBytesString.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 8,100 deterministic profiles, including all 256 one-byte payloads, nil and empty slices, malformed UTF-8, and three destination type identities. Six independent controls exercise nil and empty inputs, distinct named targets, a private named-element subslice with invalid UTF-8 and NUL, and observations before and after a write to the source. Go verifies that a prior string is unaffected by that write. Lean projects the source at the call to its byte sequence. The kernel rejected truncating the sequence and clearing the read-only flag. Invalid reflection kinds and physical layout are outside the claim. [Comparison](../../../difftest/reflect/cvt-bytes-string/check.go) · [Reviewer control](../../../difftest/reflect/cvt-bytes-string/review/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=cvtBytesString
```

Evidence SHA-256: `2338c3ca2fecf7ccd2f17d1ecabe06200855212e02886838953affd926c74af6`
