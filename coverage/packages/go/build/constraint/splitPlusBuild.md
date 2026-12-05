# Independent review of `go/build/constraint.splitPlusBuild`

**Verdict: FAITHFUL**

The splitter removes one final LF, rejects any remaining LF, and requires the comment marker at byte zero. It trims the comment before recognizing the +build token, then requires whitespace before a nonempty payload. The model mirrors these trim and byte-length checks. The proved witnesses cover the bare marker, tab and CRLF, and retention of interior whitespace. A candidate that splits and rejoins whitespace-delimited fields fails three control inputs.

The existing Go–Lean comparison replayed 51,216 cases on Go 1.27.0, Darwin/arm64, with 17,000 inputs each for seeds 17, 2718 and 65,537. The review control checks 31 deterministic profiles, including Unicode whitespace, malformed UTF-8, token boundaries, and single and double LF. Expression parsing is outside the claim.

```sh
make diff TARGET=go/build/constraint PACKAGE=go/build/constraint SYMBOL=splitPlusBuild
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/go/build/constraint/directive-review/main.go
```
Evidence SHA-256: `28d38f64d1f78745cf258172415d1c816f4b781438580f51d259ea7f217ebb13`
