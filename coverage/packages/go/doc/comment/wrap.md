# Independent review of `go/doc/comment.wrap`

**Verdict: FAITHFUL**

Independent revalidation checked the separate slice-deque transitions and rune-prefix score against the pinned source. The scoped comparison passed 60,014 cases on Go 1.27.0 darwin/arm64, with PCG seeds 17, 2718 and 65537 on stream 0. All eight reviewer controls passed. Lean rejected skipping retirement and inverting the fitting-final-line comparison. The quadratic oracle checks global optimality over the tested domain. A general proof of bridge monotonicity and global optimality remains open.

Evidence SHA-256: `75f0f1609380053fd62352a83d35a6dab74d5844f7b414b4da03a631181832a3`

Returns increasing word-index boundaries for line wrapping with the pinned lexicographic overflow and looseness score, including Unicode rune widths, punctuation penalties, and the final-line exception. The empty word slice panics, and a single word produces boundaries 0 and 1.

Eight independent native checks passed and rejected counting bytes, ignoring punctuation, and penalizing the last line. The proof covers ordered bounds and exact small inputs. Optimality and successful reconstruction for arbitrary inputs remain open; the comparison independently verifies optimal scores on the tested nonempty domain.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean. Fourteen fixed cases and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Sampled positive widths through 96, up to 23 words, Unicode, punctuation, and overlong words in multiple positions. Fixed nil and empty inputs exercise the panic.

Reuses the pinned rune-count, wrapPenalty and binary-search models and follows the source retire/fire/hire deque. Scores and counts assume native arithmetic does not wrap. Individual empty words are outside scope. Lean proves endpoint order and bounds for successful reconstruction and the exact zero-, one- and two-word rules. Universal deque optimality remains open. Native tests compare every produced score with an independent quadratic optimum and compare the exact Go and Lean breaks.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/Wrap.lean) · [Comparison](../../../../../difftest/go/doc/comment/wrap/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/wrap/review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=wrap
```
