# Independent review of `strconv.toError`

**Verdict: FAITHFUL**

The theorems cover selection of all four constructors and preserve the abstract identity in the fallback. The pinned switch uses exact sentinel equality. The independent native control checks mapped wrappers and fallback values including nil, a wrapped public syntax error, a typed nil and a noncomparable error. Routing the internal range sentinel to the syntax constructor fails the sentinel theorem. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L231-L243) · [Lean model](../../../lean/GoLean/Strconv/NumberErrors.lean)

The shared comparison ran 60,720 cases on Go 1.27.0 on darwin/arm64. It included 720 boundary cases and 20,000 each from seeds 17, 2718, and 65537. Lean represents recognized sentinels by tags and passthrough values by opaque identities. Go checks interface identity without invoking arbitrary error callbacks. [Comparison](../../../difftest/strconv/number-errors/check.go) · [Reviewer control](../../../difftest/strconv/number-errors/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=strconv SYMBOL=toError
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/number-errors/review
```

Evidence SHA-256: `1e1cc8f52543d86e953ec33decda4ed1682164e38e7c62fa329618cff610188b`
