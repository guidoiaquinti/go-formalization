# Independent review of `go/build/constraint.splitGoBuild`

**Verdict: FAITHFUL**

The splitter removes one final LF and rejects any remaining LF. The marker must start at byte zero and a nonempty payload must have a separating Unicode whitespace character. The model mirrors the pinned trim and byte-length checks. The proved witnesses cover an empty payload, ASCII separators, and exact preservation of malformed UTF-8 and NUL in the payload. A candidate replacing invalid UTF-8 fails one control input.

The existing Go–Lean comparison replayed 51,144 cases on Go 1.27.0, Darwin/arm64, with 17,000 inputs each for seeds 17, 2718 and 65,537. The review control checks 31 deterministic profiles, including Unicode whitespace, malformed UTF-8, token boundaries, and single and double LF. Expression parsing is outside the claim.

```sh
make diff TARGET=go/build/constraint PACKAGE=go/build/constraint SYMBOL=splitGoBuild
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/go/build/constraint/directive-review/main.go
```
Evidence SHA-256: `0e7bbcda3e36eb9ee57480dad11cacfa59c6d4bc4ee873007c9eadeef13f3856`
