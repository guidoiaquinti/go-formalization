# Independent review of `encoding/xml.CopyToken`

**Verdict: FAITHFUL**

Evidence SHA-256: `31971c4ca9717df3e067ef5142d25618e06f1aa516ff3654d291fac301423186`

The pinned type switch delegates the five concrete value types to their own copy methods. Lean proves type and content preservation, the attribute slice behavior, and identity for the opaque default. The native control distinguishes copies from pointers and arbitrary values passed through unchanged. Lean rejected returning CharData as Comment. The comparison passed 50,006 profiles, including six fixed cases and seeds 17, 2718, and 65537.

Pinned Go 1.27.0 on Darwin arm64. The model projects slices to nilness and visible contents with independent write views, and abstracts default values, including reference identity, as opaque tokens. Strings are immutable abstract values encoded losslessly by the comparison. Capacity, allocator failures, concurrent access and unsafe address observations are outside the claim.

[Model](../../../../lean/GoLean/Encoding/Xml/CopyToken.lean) · [Comparison](../../../../difftest/encoding/xml/copy-token/check.go) · [Reviewer control](../../../../coverage/packages/encoding/xml/controls/CopyToken/main.go)

```sh
make diff TARGET=encoding/xml PACKAGE=encoding/xml SYMBOL=CopyToken
```

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
