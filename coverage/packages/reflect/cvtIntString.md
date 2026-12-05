# Independent review of `reflect.cvtIntString`

**Verdict: FAITHFUL**

The pinned helper reads the signed input, rejects an integer whose signed int32 rune conversion would change it, and uses the ordinary integer-to-string rune conversion for the remaining inputs. The result uses the exact requested string type, carries the normalized read-only marker and drops addressability. The theorem relates the entire result to the independently stated Unicode scalar test and UTF-8 bytes, including replacement for surrogates, out-of-range values and values that would truncate into valid scalars. [Pinned conversion](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3635-L3641) · [Result construction](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3562-L3567) · [Lean model](../../../lean/GoLean/Reflect/CvtIntString.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 52,092 profiles in `make diff TARGET=reflect PACKAGE=reflect SYMBOL=cvtIntString`. The corpus includes 1,092 boundary cases and 17,000 cases each from PCG seed pairs `(17,0)`, `(103,0)`, and `(2027,0)`. The independent native control passed 64 literal expectations across named signed values, writable addressable values, ordinary private and private embedded fields, and two distinct named string targets. Both positive and negative int64 values that could wrap into ASCII produce replacement bytes. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/cvt-int-string/review`. [Reviewer control](../../../difftest/reflect/cvt-int-string/review/main.go)

Four separate Lean mutations failed the kernel proof. These removed the round trip, dropped target identity, cleared read-only state, or made the result addressable. The modeled target and permission tokens cover the corresponding observations on valid Go values. Invalid source or target kinds and memory layout are outside this review's scope.

Evidence SHA-256: `753d833e72515308c0b087519fb4e58031422e29b10ac6d7dfe7633dd498ee39`
