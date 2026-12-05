# Independent review of `encoding/gob.isExported`

**Verdict: FAITHFUL**

The repaired model uses the source-shaped UTF-8 decoder and specifies the delegated Unicode classifier as membership in the pinned uppercase ranges. The registered `gobIsExported_uppercase` theorem gives an exact equivalence for every input byte list. The first-rune theorem fixes suffix independence when decoding yields the same rune, and the ASCII theorem checks the complete ASCII rule. [Current model](../../../../lean/GoLean/Encoding/Gob/IsExported.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed all 57,180 names in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=isExported`. The current reviewer control passed 15 literal native calls and independently compared the Lean table with Go's `unicode.Is(unicode.Lu, r)` for all 1,114,112 code points. All 655 intervals and 1,886 uppercase members agreed with Unicode 17.0.0. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/is-exported/review`. [Reviewer control](../../../../difftest/encoding/gob/is-exported/review/main.go)

Adding the old ASCII-only restriction directly to the repaired Gob classifier now fails the universal membership proof, as does a mutation treating all non-ASCII first runes as uppercase. The review covers local name classification.

## Earlier HOLLOW review

The pinned helper decodes the first rune and checks its Unicode uppercase-letter category. The baseline exact comparison passed 57,180 names and the independent literal Go control passed 15 names on Darwin arm64, Go 1.27.0 and Lean 4.35.0. The native control distinguishes titlecase and uppercase, exercises an uppercase supplementary-plane letter, and checks malformed UTF-8 before ASCII uppercase bytes. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/is-exported/review`. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L572-L575) · [Reviewer control](../../../../difftest/encoding/gob/is-exported/review/main.go)

The first-rune and ASCII theorems alone were insufficient for the non-ASCII part of the claim. Adding `decide (rune < 128) &&` before the shared `containsUpper` call in `ObjectID.isExported` compiled the model, both registered theorems, and the Lean executable. The exact comparison then failed on the Go row `0 240 144 144 128 120|true`, which is U+10400 followed by `x`. The mutated model returned false. This establishes that the differential checks non-ASCII uppercase membership independently while the original proofs allow it to disappear. [Model](../../../../lean/GoLean/Encoding/Gob/IsExported.lean) · [Shared classifier](../../../../lean/GoLean/Go/Types/ObjectID.lean)

Evidence SHA-256: `92ebb60daffd9ee5c39e930866ff0a54c2c678a046df10af231b26d46bbbf31b`
