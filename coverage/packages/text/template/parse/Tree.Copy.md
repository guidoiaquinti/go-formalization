# Independent review of `text/template/parse.Tree.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `136553e1c911150d88508af8e05573816a2dc9a79e86a3cc2220817a498840cf`

Pinned Go Tree.Copy preserves the selected metadata and uses the delegated root copy. Its omitted fields, including Mode and lookahead state, are zero. Tree.backup increments the counter with native signed wraparound and leaves token slots unchanged. The Lean proofs describe the corresponding projections, including nil receivers and delegated copy failure. Recursive root copying and subsequent token consumption are outside scope.

The comparison passed 51,064 profiles per method on Go 1.27.0, Darwin arm64, including 64 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The native reviewer control checked root and child identity and rejected retaining Mode during copy or clearing a token slot during backup.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TreeCopyBackup.lean) · [Comparison](../../../../../difftest/text/template/parse/tree-copy-backup/check.go) · [Control](../../../../../difftest/text/template/parse/tree-copy-backup/review/main.go)
