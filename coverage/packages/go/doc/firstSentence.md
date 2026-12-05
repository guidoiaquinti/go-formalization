# Independent review of `go/doc.firstSentence`

**Verdict: FAITHFUL**

Evidence SHA-256: `9da16e30af0cbefce91baba0792c3ce67791a119003a623fbc5e12179d6b21d4`

The pinned scanner normalizes LF, CR and tab only for the stopping decision, tracks the three preceding runes, and returns a prefix of the original bytes. Lean proves an exact cut at the first qualifying offset from a separately enumerated list, and proves prefix preservation. The proof uses pinned Unicode uppercase classification and UTF-8 width. The native oracle independently walks indexed rune positions.

The comparison passed 51,015 profiles on Go 1.27.0, Darwin arm64, including 15 boundaries and PCG pairs (17,0), (103,0), and (2027,0). The independent control checks nine cases spanning uppercase abbreviations, raw bytes, Unicode full stops, and the difference between ASCII and non-ASCII spaces. Lean rejected bypassing early termination.

[Model](../../../../lean/GoLean/Go/Doc/Synopsis.lean) · [Comparison](../../../../difftest/go/doc/first-sentence/check.go) · [Reviewer control](../../../../difftest/go/doc/first-sentence-review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=firstSentence
```
