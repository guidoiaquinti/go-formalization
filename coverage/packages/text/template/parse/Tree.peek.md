# Independent review of `text/template/parse.Tree.peek`

**Verdict: FAITHFUL**

Evidence SHA-256: `7425e9531aea731d8ec9930c8d492a389c697f66ee784eb114d86ab4559982ad`

Pinned Go consumes a positive lookahead count in next and preserves it in peek. The Lean proofs characterize buffered reads, delegated lexer fetches, and the partial state on a missing lexer or invalid index. The Go comparison also checks a real lexer against one independent nextItem step. Full lexer semantics remain delegated.

The native comparison passed 51,160 profiles per declaration on Go 1.27.0, Darwin arm64, including 160 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The control rejects interchanging the buffered methods and checks that a missing lexer leaves peekCount at one for peek and zero for next.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TreeLookahead.lean) · [Comparison](../../../../../difftest/text/template/parse/tree-lookahead/check.go) · [Control](../../../../../difftest/text/template/parse/tree-lookahead/review/main.go)
