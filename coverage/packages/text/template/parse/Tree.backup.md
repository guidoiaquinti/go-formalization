# Independent review of `text/template/parse.Tree.backup`

**Verdict: FAITHFUL**

Evidence SHA-256: `10d8882a8db95e68693e7d77a5a0ee101171a3a3b8ddf87b0cf8f345aeab291c`

Pinned Go Tree.Copy preserves the selected metadata and uses the delegated root copy. Its omitted fields, including Mode and lookahead state, are zero. Tree.backup increments the counter with native signed wraparound and leaves token slots unchanged. The Lean proofs describe the corresponding projections, including nil receivers and delegated copy failure. Recursive root copying and subsequent token consumption are outside scope.

The comparison passed 51,064 profiles per method on Go 1.27.0, Darwin arm64, including 64 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The native reviewer control checked root and child identity and rejected retaining Mode during copy or clearing a token slot during backup.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TreeCopyBackup.lean) · [Comparison](../../../../../difftest/text/template/parse/tree-copy-backup/check.go) · [Control](../../../../../difftest/text/template/parse/tree-copy-backup/review/main.go)
