# Independent review of `go/build/constraint.IsGoBuild`

**Verdict: FAITHFUL**

The public predicate discards the splitter payload and returns success. The model proves a bare directive is accepted, a second terminal LF causes rejection, and a leading ASCII space prevents the marker from starting at byte zero. The control checks the leading-space witness and rejects a candidate that trims the line before recognition on one input.

The existing Go–Lean comparison replayed 51,144 cases on Go 1.27.0, Darwin/arm64, with 17,000 inputs each for seeds 17, 2718 and 65,537. The review control checks 31 deterministic profiles, including Unicode whitespace, malformed UTF-8, token boundaries, and single and double LF. Expression parsing is outside the claim.

```sh
make diff TARGET=go/build/constraint PACKAGE=go/build/constraint SYMBOL=IsGoBuild
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/go/build/constraint/directive-review/main.go
```
Evidence SHA-256: `df3fdb81ae66f7ada3889dd6411e1a408e44dd918fec5af46e6bf39d9a525ff9`
