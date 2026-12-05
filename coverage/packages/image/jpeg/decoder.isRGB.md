# Independent review of `image/jpeg.decoder.isRGB`

**Verdict: FAITHFUL**

Evidence SHA-256: `45c0fa0b7812be93a68c18309733ab3cc616ebb8d08bacc2f50d161c5e373ad6`

The independent reviewer checked Go 1.27.0 `reader.go` lines 745–755 and the
zero-valued Adobe transform constant against the Lean model. JFIF takes
precedence over the Adobe transform and component IDs. The two Lean theorems
cover JFIF precedence and Adobe transform zero in the absence of JFIF.
The comparison checks the complete result against both Go and a Boolean
specification using all metadata flags and representative component ID classes.

On darwin/arm64 the comparison passed 68,192 cases, including 60,000 randomized
cases with PCG seeds (17,0), (103,0), and (2027,0). The review control agreed
with Go on all 8,192 metadata combinations and detected the Adobe-first mutant
on eight. For example, with JFIF and Adobe validity both true, transform zero,
and all IDs zero, Go returns false and the mutant returns true.

```sh
make diff TARGET=image/jpeg PACKAGE=image/jpeg SYMBOL=decoder.isRGB
```

[Model](../../../../lean/GoLean/Image/Jpeg/IsRGB.lean) · [Comparison](../../../../difftest/image/jpeg/is-rgb/check.go) · [Reviewer control](../../../../difftest/image/jpeg/is-rgb/review/main.go)
